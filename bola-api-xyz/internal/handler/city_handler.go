package handler

import (
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CityHandler struct {
	cityService service.CityService
}

func NewCityHandler(citySvc service.CityService) *CityHandler {
	return &CityHandler{cityService: citySvc}
}

func (h *CityHandler) Create(c *gin.Context) {
	var city domain.City
	var cityRequest domain.CityRequest
	if err := c.ShouldBindJSON(&cityRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := h.cityService.Create(&city, cityRequest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, city)
}

func (h *CityHandler) GetByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	city, err := h.cityService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "city not found"})
		return
	}

	c.JSON(http.StatusOK, city)
}

func (h *CityHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var city domain.City
	var cityRequest domain.CityRequest
	if err := c.ShouldBindJSON(&cityRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	city.ID = id

	if err := h.cityService.Update(&city, cityRequest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, city)
}

func (h *CityHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.cityService.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "city deleted"})
}

func (h *CityHandler) List(c *gin.Context) {
	cities, err := h.cityService.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cities})
}
