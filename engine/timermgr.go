package engine

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gokins/core/common"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"github.com/sirupsen/logrus"
)

// timerTickInterval controls how often the TimerEngine run loop fires.
// It is a variable (not a constant) so tests can override it.
var timerTickInterval = time.Second

type TimerEngine struct {
	tasklk sync.RWMutex
	tasks  map[string]*timerExec

	// wakeCh is a buffered channel used to notify the run loop that new
	// work has been enqueued (e.g. via Refresh). Buffered with capacity 1
	// so that callers never block even if the run loop is busy processing.
	wakeCh chan struct{}
	// stopCh is closed by Stop to signal the run loop to exit immediately.
	stopCh chan struct{}
	// stopOnce ensures Stop is idempotent and safe to call multiple times.
	stopOnce sync.Once
}
type timerExec struct {
	tt   *model.TTrigger
	typ  int64
	tms  time.Time
	tick time.Time
}

func StartTimerEngine() *TimerEngine {
	c := &TimerEngine{
		tasks:  make(map[string]*timerExec),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
	go func() {
		defer util.RecoverLog("TimerEngine.main")
		c.refresh()
		ticker := time.NewTicker(timerTickInterval)
		defer ticker.Stop()
		for comm.Ctx.Err() == nil {
			select {
			case <-c.stopCh:
				return
			case <-c.wakeCh:
				// Drain any pending notification to avoid stale signals
				select {
				case <-c.wakeCh:
				default:
				}
			case <-ticker.C:
			}
			c.run()
		}
	}()
	return c
}

// Stop signals the run loop to exit. Safe to call multiple times from
// concurrent goroutines.
func (c *TimerEngine) Stop() {
	if c.stopCh != nil {
		c.stopOnce.Do(func() {
			close(c.stopCh)
		})
	}
}

// wake sends a non-blocking signal to the run loop to process pending
// timers immediately instead of waiting for the next tick.
func (c *TimerEngine) wake() {
	if c.wakeCh != nil {
		select {
		case c.wakeCh <- struct{}{}:
		default:
		}
	}
}
func (c *TimerEngine) run() {
	defer util.RecoverLog("TimerEngine.run")

	c.tasklk.RLock()
	tasks := make([]*timerExec, 0, len(c.tasks))
	for _, v := range c.tasks {
		tasks = append(tasks, v)
	}
	c.tasklk.RUnlock()

	for _, v := range tasks {
		c.execItem(v)
	}
}
func (c *TimerEngine) execItem(v *timerExec) {
	defer util.RecoverLog("TimerEngine.execItem")
	if time.Since(v.tick) > 0 {
		now := time.Now()
		logrus.Debugf("Timer(%s[%d]:%s) tick on:%s", v.tt.Name, v.typ, now.Format(common.TimeFmt), v.tick.Format(common.TimeFmt))
		switch v.typ {
		case 0:
			go func(id string) {
				defer util.RecoverLog("TimerEngine.delete")
				c.Delete(id)
			}(v.tt.Id)
			time.Sleep(time.Millisecond * 10)
		case 1:
			v.tick = now.Add(time.Minute)
		case 2:
			v.tick = now.Add(time.Hour)
		case 3:
			v.tick = now.Add(time.Hour * 24)
		case 4:
			v.tick = now.Add(time.Hour * 24 * 7)
		case 5:
			v.tick = now.Add(time.Hour * 24 * 30)
		}

		rb, err := service.TriggerTimer(comm.Ctx, v.tt)
		if err != nil {
			logrus.Errorf("TriggerTimer err:%v", err)
		} else {
			Mgr.BuildEgn().Put(rb)
		}
	}
}

func (c *TimerEngine) refresh() {
	defer util.RecoverLog("TimerEngine.refresh")
	var ls []*model.TTrigger
	if err := comm.Db.Context(comm.Ctx).Where("enabled = 1 AND types = 'timer'").Find(&ls); err != nil {
		logrus.Errorf("TimerEngine refresh find err: %v", err)
		return
	}

	for _, v := range ls {
		err := c.resetOne(v)
		if err != nil {
			logrus.Errorf("TimerEngine resetOne err:%v", err)
		}
	}
}
func (c *TimerEngine) resetOne(tmr *model.TTrigger) (rterr error) {
	defer util.RecoverResult(&rterr, "TimerEngine.resetOne")
	if tmr.Types != "timer" {
		return fmt.Errorf("%w: expected 'timer', got '%s'", ErrInvalidTriggerType, tmr.Types)
	}
	mp := hbtp.Map{}
	err := json.Unmarshal([]byte(tmr.Params), &mp)
	if err != nil {
		return fmt.Errorf("unmarshal trigger params: %w", err)
	}
	typ, err := mp.GetInt("timerType")
	if err != nil {
		return fmt.Errorf("get timerType: %w", err)
	}
	dates := mp.GetString("dates")
	tms, err := time.ParseInLocation(time.RFC3339Nano, dates, time.Local)
	if err != nil {
		return fmt.Errorf("parse dates %q: %w", dates, err)
	}
	c.tasklk.Lock()
	defer c.tasklk.Unlock()
	switch typ {
	case 0:
		if time.Since(tms) < 0 {
			t, ok := c.tasks[tmr.Id]
			if !ok {
				t = &timerExec{
					tt: tmr,
				}
				c.tasks[tmr.Id] = t
			}
			t.typ = typ
			t.tms = tms
			t.tick = tms
			logrus.Debugf("Timer add(%s[%d]:%s) tick on:%s", tmr.Name, typ, tms.Format(common.TimeFmt), t.tick.Format(common.TimeFmt))
		}
	case 1, 2, 3, 4, 5:
		now := time.Now()
		t, ok := c.tasks[tmr.Id]
		if !ok {
			t = &timerExec{
				tt: tmr,
			}
			c.tasks[tmr.Id] = t
		}
		t.typ = typ
		t.tms = tms
		switch typ {
		case 1:
			t.tick = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), tms.Second(), 0, time.Local)
			if time.Since(t.tick) > 0 {
				t.tick = t.tick.Add(time.Minute)
			}
		case 2:
			t.tick = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), tms.Minute(), tms.Second(), 0, time.Local)
			if time.Since(t.tick) > 0 {
				t.tick = t.tick.Add(time.Hour)
			}
		case 3:
			t.tick = time.Date(now.Year(), now.Month(), now.Day(), tms.Hour(), tms.Minute(), tms.Second(), 0, time.Local)
			if time.Since(t.tick) > 0 {
				t.tick = t.tick.Add(time.Hour * 24)
			}
		case 4:
			t.tick = time.Date(now.Year(), now.Month(), tms.Day(), tms.Hour(), tms.Minute(), tms.Second(), 0, time.Local)
			if time.Since(t.tick) > 0 {
				t.tick = t.tick.Add(time.Hour * 24 * 7)
			}
		case 5:
			t.tick = time.Date(now.Year(), now.Month(), tms.Day(), tms.Hour(), tms.Minute(), tms.Second(), 0, time.Local)
			if time.Since(t.tick) > 0 {
				t.tick = t.tick.Add(time.Hour * 24 * 30)
			}
		}
		logrus.Debugf("Timer add(%s[%d]:%s) tick on:%s", tmr.Name, typ, tms.Format(common.TimeFmt), t.tick.Format(common.TimeFmt))
	}
	return nil
}
func (c *TimerEngine) Refresh(tmrid string) error {
	if tmrid == "" {
		return fmt.Errorf("timer id is empty: %w", ErrEmptyParams)
	}
	tmr := &model.TTrigger{}
	ok, err := comm.Db.Context(comm.Ctx).Where("id=?", tmrid).Get(tmr)
	if err != nil {
		return fmt.Errorf("query trigger %s: %w", tmrid, err)
	}
	if !ok || tmr.Enabled != 1 {
		c.Delete(tmrid)
		return fmt.Errorf("trigger %s not found or disabled: %w", tmrid, ErrBuildNotFound)
	}
	err = c.resetOne(tmr)
	if err != nil {
		return err
	}
	// Wake the run loop to process the new/updated timer immediately
	c.wake()
	return nil
}
func (c *TimerEngine) Delete(tmrid string) {
	c.tasklk.Lock()
	delete(c.tasks, tmrid)
	c.tasklk.Unlock()
}
