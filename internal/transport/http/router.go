package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry021/internal/application"
	appmw "github.com/wyw14/cry021/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *Handler, tokens application.TokenManager, logger *zap.Logger, timeout time.Duration, origins []string) *gin.Engine {
	r := gin.New()
	r.Use(appmw.RequestID(), appmw.Recover(logger), appmw.Logger(logger), appmw.SecurityHeaders(), appmw.CORS(origins), appmw.Timeout(timeout))
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Readiness)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", h.Register)
		v1.POST("/auth/login", h.Login)
		v1.POST("/auth/refresh", h.Refresh)
		v1.POST("/auth/logout", h.Logout)
	}
	secured := v1.Group("")
	secured.Use(appmw.Auth(tokens))
	{
		secured.POST("/households", h.CreateHousehold)
		secured.POST("/households/:householdID/invitations", h.Invite)
		secured.POST("/invitations/:invitationID/accept", h.AcceptInvitation)
		secured.POST("/households/:householdID/transfer", h.TransferOwnership)
		secured.POST("/households/:householdID/equipmentItems", h.CreateEquipmentItem)
		secured.GET("/households/:householdID/equipmentItems", h.SearchEquipmentItems)
		secured.GET("/households/:householdID/activity", h.Activity)
		secured.GET("/households/:householdID/stats", h.HouseholdStats)
		secured.PATCH("/equipmentItems/:equipmentItemID/status", h.TransitionEquipmentItem)
		secured.POST("/equipmentItems/:equipmentItemID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
