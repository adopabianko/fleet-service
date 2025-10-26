package http

import (
	"context"
	"net/http"
	"strconv"

	"github.com/adopabianko/fleet-service/internal/domain/vehicle"
	"github.com/adopabianko/fleet-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type VehicleHandler struct {
	uc *usecase.VehicleUsecase
}

func NewVehicleHandler(r *gin.Engine, uc *usecase.VehicleUsecase) {
	h := &VehicleHandler{uc: uc}
	r.GET("/vehicles/:id/location", h.getLast)
	r.GET("/vehicles/:id/history", h.getHistory)
}

func NewHealthHandler(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func (h *VehicleHandler) getLast(c *gin.Context) {
	id := c.Param("id")
	loc, err := h.uc.Repo.GetLast(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, loc)
}

func (h *VehicleHandler) getHistory(c *gin.Context) {
	id := c.Param("id")
	start, _ := strconv.ParseInt(c.Query("start"), 10, 64)
	end, _ := strconv.ParseInt(c.Query("end"), 10, 64)
	locs, err := h.uc.Repo.GetHistory(context.Background(), id, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if locs == nil {
		locs = []vehicle.Location{}
	}

	c.JSON(http.StatusOK, locs)
}
