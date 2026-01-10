package handlers

import (
	"net/http"
	"strconv"

	"manajemen-armada/internal/services"

	"github.com/gin-gonic/gin"
)

type ILocationHandler interface {
	GetLastLocation(c *gin.Context)
	GetLocationHistory(c *gin.Context)
}

type locationHandler struct {
	Service services.ILocationService
}

func NewLocationHandler(s services.ILocationService) ILocationHandler {
	return &locationHandler{Service: s}
}

func (h *locationHandler) GetLastLocation(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")
	if vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "vehicle_id is required",
		})
		return
	}

	location, err := h.Service.GetLastLocation(vehicleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "location not found",
		})
		return
	}

	c.JSON(http.StatusOK, location)
}

func (h *locationHandler) GetLocationHistory(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")
	startStr := c.Query("start")
	endStr := c.Query("end")

	if vehicleID == "" || startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "vehicle_id, start, and end are required",
		})
		return
	}

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start"})
		return
	}

	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end"})
		return
	}

	history, err := h.Service.GetLocationHistory(vehicleID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch history",
		})
		return
	}

	c.JSON(http.StatusOK, history)
}
