package engine

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gokins/core/common"
	"github.com/gokins/core/utils"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/runner/runners"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"github.com/sirupsen/logrus"
)

type HbtpRunner struct {
}

// AuthTimeWindow is the maximum allowed age for a request timestamp.
// Requests with timestamps older than this window are rejected to prevent
// replay attacks. 5 minutes is a reasonable balance between clock skew
// tolerance and security.
const AuthTimeWindow = 5 * time.Minute

// ErrAuthParamEmpty is returned when required authentication parameters are missing.
var ErrAuthParamEmpty = errors.New("auth parameter empty or invalid length")

// ErrAuthSignatureMismatch is returned when the computed signature does not match the provided one.
var ErrAuthSignatureMismatch = errors.New("authentication failed")

// ErrAuthTimesInvalid is returned when the timestamp cannot be parsed as an integer.
var ErrAuthTimesInvalid = errors.New("times parameter is not a valid integer")

// ErrAuthTimestampExpired is returned when the timestamp falls outside the allowed AuthTimeWindow.
var ErrAuthTimestampExpired = errors.New("timestamp expired")

// validateHbtpAuth performs pure authentication validation without any I/O.
// It returns nil on success, or a wrapped sentinel error describing the failure.
//
// Parameters:
//   - cmds: the command name (must be non-empty)
//   - times: the unix timestamp as a string (length must be > 5)
//   - random: the random nonce string (length must be >= 20)
//   - sign: the MD5 signature (must be non-empty)
//   - secret: the server secret used for signature computation
//   - now: the current time (injected for testability)
func validateHbtpAuth(cmds, times, random, sign, secret string, now time.Time) error {
	if cmds == "" || len(times) <= 5 || len(random) < 20 || sign == "" {
		return fmt.Errorf("%w: cmds=%q, times(len=%d), random(len=%d), sign=%q",
			ErrAuthParamEmpty, cmds, len(times), len(random), sign)
	}
	expectedSign := utils.Md5String(cmds + random + times + secret)
	if sign != expectedSign {
		return fmt.Errorf("%w: signature mismatch for command %q", ErrAuthSignatureMismatch, cmds)
	}
	tm, err := strconv.ParseInt(times, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: %q: %w", ErrAuthTimesInvalid, times, err)
	}
	tms := time.Unix(tm, 0)
	age := now.Sub(tms)
	if age < -AuthTimeWindow || age > AuthTimeWindow {
		return fmt.Errorf("%w: age=%v, window=±%v", ErrAuthTimestampExpired, age, AuthTimeWindow)
	}
	return nil
}

func (HbtpRunner) AuthFun() hbtp.AuthFun {
	return func(c *hbtp.Context) bool {
		cmds := c.Command()
		times := c.Args().Get("times")
		random := c.Args().Get("random")
		sign := c.Args().Get("sign")

		err := validateHbtpAuth(cmds, times, random, sign, comm.Cfg.Server.Secret, time.Now())
		if err != nil {
			// Map the wrapped error to an appropriate response message
			switch {
			case errors.Is(err, ErrAuthParamEmpty):
				_ = c.ResString(hbtp.ResStatusAuth, "auth param err")
			case errors.Is(err, ErrAuthSignatureMismatch):
				logrus.Warnf("hbtp runner auth failed: signature mismatch for command %q", cmds)
				_ = c.ResString(hbtp.ResStatusAuth, "authentication failed")
			case errors.Is(err, ErrAuthTimesInvalid):
				_ = c.ResString(hbtp.ResStatusAuth, "times err:"+errors.Unwrap(errors.Unwrap(err)).Error())
			case errors.Is(err, ErrAuthTimestampExpired):
				logrus.Warnf("hbtp runner auth failed: timestamp expired for command %q", cmds)
				_ = c.ResString(hbtp.ResStatusAuth, "timestamp expired")
			}
			return false
		}

		tm, _ := strconv.ParseInt(times, 10, 64)
		tms := time.Unix(tm, 0)
		hbtp.Debugf("HbtpRunnerAuth parse.times:%s", tms.Format(common.TimeFmt))
		return true
	}
}
func (HbtpRunner) ServerInfo(c *hbtp.Context) {
	rts, err := Mgr.brun.ServerInfo()
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResJson(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) PullJob(c *hbtp.Context, m *runners.ReqPullJob) {
	rts, err := Mgr.brun.PullJob(m.Name, m.Plugs)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResJson(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) CheckCancel(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	_ = c.ResString(hbtp.ResStatusOk, fmt.Sprintf("%t", Mgr.brun.CheckCancel(buildID)))
}
func (HbtpRunner) Update(c *hbtp.Context, m *runners.UpdateJobInfo) {
	err := Mgr.brun.Update(m)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, "ok")
}
func (HbtpRunner) UpdateCmd(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	cmdID := c.ReqHeader().GetString("cmdID")
	fs, err := c.ReqHeader().GetInt("fs")
	code, _ := c.ReqHeader().GetInt("code")
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	err = Mgr.brun.UpdateCmd(buildID, jobID, cmdID, int(fs), int(code))
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, "ok")
}
func (HbtpRunner) PushOutLine(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	cmdID := c.ReqHeader().GetString("cmdID")
	bs := c.ReqHeader().GetString("bs")
	iserr := c.ReqHeader().GetBool("iserr")
	err := Mgr.brun.PushOutLine(buildID, jobID, cmdID, bs, iserr)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, "ok")
}
func (HbtpRunner) FindJobId(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	stgNm := c.ReqHeader().GetString("stgNm")
	stpNm := c.ReqHeader().GetString("stpNm")
	rts, ok := Mgr.brun.FindJobId(buildID, stgNm, stpNm)
	if !ok {
		_ = c.ResString(hbtp.ResStatusNotFound, "")
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) ReadDir(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	pth := c.ReqHeader().GetString("pth")
	fs, err := c.ReqHeader().GetInt("fs")
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	rts, err := Mgr.brun.ReadDir(int(fs), buildID, pth)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResJson(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) ReadFile(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	pth := c.ReqHeader().GetString("pth")
	fs, err := c.ReqHeader().GetInt("fs")
	start, _ := c.ReqHeader().GetInt("start")
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	flsz, flr, err := Mgr.brun.ReadFile(int(fs), buildID, pth, start)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	defer func() { _ = flr.Close() }()
	_ = c.ResString(hbtp.ResStatusOk, fmt.Sprintf("%d", flsz))
	bts := make([]byte, 10240)
	for comm.Ctx.Err() == nil {
		n, readErr := flr.Read(bts)
		if n <= 0 {
			break
		}
		if readErr != nil {
			break
		}
		_, err := c.Conn().Write(bts[:n])
		if err != nil {
			break
		}
	}
}
func (HbtpRunner) GetEnv(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	key := c.ReqHeader().GetString("key")
	rts, ok := Mgr.brun.GetEnv(buildID, jobID, key)
	if !ok {
		_ = c.ResString(hbtp.ResStatusNotFound, "")
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) GenEnv(c *hbtp.Context, env utils.EnvVal) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	err := Mgr.brun.GenEnv(buildID, jobID, env)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, "ok")
}
func (HbtpRunner) StatFile(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	dir := c.ReqHeader().GetString("dir")
	pth := c.ReqHeader().GetString("pth")
	fs, err := c.ReqHeader().GetInt("fs")
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	stat, err := Mgr.brun.StatFile(int(fs), buildID, jobID, dir, pth)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResJson(hbtp.ResStatusOk, stat)
}
func (HbtpRunner) UploadFile(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	jobID := c.ReqHeader().GetString("jobID")
	dir := c.ReqHeader().GetString("dir")
	pth := c.ReqHeader().GetString("pth")
	start, _ := c.ReqHeader().GetInt("start")
	fs, err := c.ReqHeader().GetInt("fs")
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	flw, err := Mgr.brun.UploadFile(int(fs), buildID, jobID, dir, pth, start)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	defer func() { _ = flw.Close() }()
	_ = c.ResString(hbtp.ResStatusOk, "ok")

	bts := make([]byte, 10240)
	for comm.Ctx.Err() == nil {
		n, readErr := c.Conn().Read(bts)
		if n <= 0 {
			break
		}
		if readErr != nil {
			break
		}
		_, err := flw.Write(bts[:n])
		if err != nil {
			break
		}
	}
}
func (HbtpRunner) FindArtVersionId(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	idnt := c.ReqHeader().GetString("idnt")
	name := c.ReqHeader().GetString("name")
	rts, err := Mgr.brun.FindArtVersionId(buildID, idnt, name)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, rts)
}
func (HbtpRunner) NewArtVersionId(c *hbtp.Context) {
	buildID := c.ReqHeader().GetString("buildID")
	idnt := c.ReqHeader().GetString("idnt")
	name := c.ReqHeader().GetString("name")
	rts, err := Mgr.brun.NewArtVersionId(buildID, idnt, name)
	if err != nil {
		_ = c.ResString(hbtp.ResStatusErr, err.Error())
		return
	}
	_ = c.ResString(hbtp.ResStatusOk, rts)
}
