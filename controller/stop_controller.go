// 文件路径: campus-bus/controller/stop_controller.go
package controller

import (
	"campus-bus/model"
	"campus-bus/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetStops 处理获取站点的请求，支持全量查询和按路线查询
func GetStops(c *gin.Context) {
	routeIDStr := c.Query("route_id")
	if routeIDStr == "" {
		// 全量查询
		stops, err := service.GetAllStops()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stops"})
			return
		}
		c.JSON(http.StatusOK, stops)
		return
	}

	// 按路线查询
	routeID, err := strconv.ParseUint(routeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid route_id"})
		return
	}

	stops, err := service.GetStopsByRouteID(uint(routeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stops"})
		return
	}
	c.JSON(http.StatusOK, stops)
}

// GetStopsByRouteID 处理根据路线ID获取站点的请求
func GetStopsByRouteID(c *gin.Context) {
	routeIDStr := c.Query("route_id")
	if routeIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "route_id is required"})
		return
	}

	routeID, err := strconv.ParseUint(routeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid route_id"})
		return
	}

	stops, err := service.GetStopsByRouteID(uint(routeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stops"})
		return
	}
	c.JSON(http.StatusOK, stops)
}

// CreateStop 处理创建站点的请求
func CreateStop(c *gin.Context) {
	var input model.Stop
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := service.CreateStop(input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create stop"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stop created successfully"})
}
