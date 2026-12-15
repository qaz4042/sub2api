package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *ChannelMonitorUserHandler) ExportChannelStatus(c *gin.Context, ids map[int64]struct{}, group string) {
	if !h.featureEnabled(c) {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	snapshot, err := h.monitorService.ExportChannelStatus(c.Request.Context(), ids, group)
	if err != nil {
		slog.Warn("channel status export failed", "error", err)
		c.Status(http.StatusServiceUnavailable)
		return
	}
	c.JSON(http.StatusOK, snapshot)
}
