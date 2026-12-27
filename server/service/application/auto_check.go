package application

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"NanoKVM-Server/proto"
)

// AutoCheckOffFlag : while this file exists, nothing asks for new versions on
// its own (scheduled checks, loading the web page). Checks started by hand and
// online or offline updates keep working.
var AutoCheckOffFlag = "/etc/kvm/rigel_no_auto_update_check"

// errNotChecked : automatic checks are off and nobody has checked by hand yet.
var errNotChecked = errors.New("not checked for updates")

// AutoCheckEnabled : on unless the flag file is there. A flag that cannot be
// read counts as there: when in doubt, send nothing.
func AutoCheckEnabled() bool {
	_, err := os.Stat(AutoCheckOffFlag)
	return errors.Is(err, os.ErrNotExist)
}

func setAutoCheck(enabled bool) error {
	if enabled {
		if err := os.Remove(AutoCheckOffFlag); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(AutoCheckOffFlag), 0o755); err != nil {
		return err
	}
	return os.WriteFile(AutoCheckOffFlag, []byte("1"), 0o644)
}

func (s *Service) GetAutoCheck(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, &proto.GetAutoCheckRsp{Enabled: AutoCheckEnabled()})
}

func (s *Service) SetAutoCheck(c *gin.Context) {
	var req proto.SetAutoCheckReq
	var rsp proto.Response

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}
	if err := setAutoCheck(req.Enable); err != nil {
		log.Errorf("failed to save the automatic update check setting: %s", err)
		rsp.ErrRsp(c, -2, "save failed")
		return
	}
	rsp.OkRsp(c)
	log.Debugf("set automatic update check: %t", req.Enable)
}
