package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Track struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Path []Point `json:"path"`
}

var tracks = make(map[string]Track)

func main() {
	r := gin.Default()

	// Configure CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/api/tracks", func(c *gin.Context) {
		var newTrack Track
		if err := c.BindJSON(&newTrack); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		tracks[newTrack.ID] = newTrack
		c.JSON(http.StatusCreated, newTrack)
	})

	r.GET("/api/tracks/:id", func(c *gin.Context) {
		id := c.Param("id")
		track, ok := tracks[id]
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "track not found"})
			return
		}
		c.JSON(http.StatusOK, track)
	})

	r.GET("/api/tracks", func(c *gin.Context) {
		var list []Track
		for _, t := range tracks {
			list = append(list, t)
		}
		c.JSON(http.StatusOK, list)
	})

	r.Run(":8080")
}
