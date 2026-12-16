package engine

import (
	"context"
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

type TimerEngine struct {
	tasklk sync.RWMutex
	tasks  map[string]*timerExec

	// stopCh is closed by Stop to signal the run loop to exit.
	stopCh chan struct{}
	// stopOnce ensures Stop is idempotent.
	stopOnce sync.Once
	// wakeCh signals the run loop to re-check timers immediately (e.g. after Refresh).
	wakeCh chan struct{}
}
type timerExec struct {
	tt   *model.TTrigger
	typ  int64
	tms  time.Time
	tick time.Time
}

func StartTimerEngine(ctx context.Context) *TimerEngine {
	c := &TimerEngine{
		tasks:  make(map[string]*timerExec),
		stopCh: make(chan struct{}),
		wakeCh: make(chan struct{}, 1),
	}
	go func() {
		defer util.RecoverLog("TimerEngine.main")
		c.refresh(ctx)
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-c.stopCh:
				return
			case <-ticker.C:
				c.run(ctx)
			case <-c.wakeCh:
				c.run(ctx)
			}
		}
	}()
	return c
}
func (c *TimerEngine) run(ctx context.Context) {
	defer util.RecoverLog("TimerEngine.run")

	c.tasklk.RLock()
	tasks := make([]*timerExec, 0, len(c.tasks))
	for _, v := range c.tasks {
		tasks = append(tasks, v)
	}
	c.tasklk.RUnlock()

	for _, v := range tasks {
		c.execItem(ctx, v)
	}
}
func (c *TimerEngine) execItem(ctx context.Context, v *timerExec) {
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

		rb, err := service.TriggerTimer(ctx, v.tt)
		if err != nil {
			logrus.Errorf("TriggerTimer err:%v", err)
		} else {
			Mgr.BuildEgn().Put(rb)
		}
	}
}

func (c *TimerEngine) refresh(ctx context.Context) {
	defer util.RecoverLog("TimerEngine.refresh")
	var ls []*model.TTrigger
	if err := comm.Db.Context(ctx).Where("enabled = 1 AND types = 'timer'").Find(&ls); err != nil {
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
	// Use background context for DB query since this is called from HTTP handlers
	// and should not be canceled if the request context is canceled.
	ctx := context.Background()
	ok, err := comm.Db.Context(ctx).Where("id=?", tmrid).Get(tmr)
	if err != nil {
		return fmt.Errorf("query trigger %s: %w", tmrid, err)
	}
	if !ok || tmr.Enabled != 1 {
		c.Delete(tmrid)
		return fmt.Errorf("trigger %s not found or disabled: %w", tmrid, ErrBuildNotFound)
	}
	return c.resetOne(tmr)
}
func (c *TimerEngine) Delete(tmrid string) {
	c.tasklk.Lock()
	delete(c.tasks, tmrid)
	c.tasklk.Unlock()
}

// Stop signals the timer engine run loop to exit. It is idempotent.
func (c *TimerEngine) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
}

// Wake signals the run loop to re-check timers immediately (e.g. after external changes).
func (c *TimerEngine) Wake() {
	select {
	case c.wakeCh <- struct{}{}:
	default:
		// wake channel already has a pending signal
	}
}
