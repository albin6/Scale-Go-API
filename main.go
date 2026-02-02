package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const API_URL = "https://jsonplaceholder.typicode.com/users"

var ctx = context.Background()

func fakeDB(id string) (interface{}, error) {
	time.Sleep(2 * time.Second)

	resp, err := http.Get(API_URL + "/" + id)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}

func main() {
	r := gin.Default()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	r.GET("/user/:id", func(c *gin.Context) {
		id := c.Param("id")

		cachedData, err := rdb.Get(ctx, id).Result()
		if err == nil {
			var data interface{}
			json.Unmarshal([]byte(cachedData), &data)
			c.JSON(http.StatusOK, data)
			return
		}

		data, err := fakeDB(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Something went wrong",
			})
			return
		}

		jsonData, _ := json.Marshal(data)
		rdb.Set(ctx, id, jsonData, 60*time.Second)

		c.JSON(http.StatusOK, data)
	})

	r.Run(":3000")
}
