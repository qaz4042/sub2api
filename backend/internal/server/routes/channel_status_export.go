package routes

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterChannelStatusExport(r *gin.Engine, h *handler.ChannelMonitorUserHandler, cfg config.ChannelStatusExportConfig) {
	if h == nil || cfg.Token == "" {
		return
	}
	if len(cfg.Token) < 32 || strings.ContainsAny(cfg.Token, " \t\r\n") {
		log.Print("Channel status export disabled: invalid service token")
		return
	}
	group := strings.TrimSpace(cfg.MonitorGroup)
	ids := make(map[int64]struct{})
	if group == "" {
		for _, value := range strings.Split(cfg.MonitorIDs, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil || id <= 0 {
				log.Print("Channel status export disabled: configure a monitor group or valid monitor IDs")
				return
			}
			ids[id] = struct{}{}
		}
	}
	expected := sha256.Sum256([]byte(cfg.Token))
	r.GET("/api/internal/v1/channel-status", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		actual := sha256.Sum256([]byte(token))
		if !ok || subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.Status(http.StatusUnauthorized)
			return
		}
		h.ExportChannelStatus(c, ids, group)
	})
}
