package main

import (
	"gee-web/gee"
	"net/http"
)

func main() {
	r := gee.New()

	r.GET("/hello", func(c *gee.Context) {
		name := c.Query("name")
		if name == "" {
			name = "stranger"
		}
		c.String(http.StatusOK, "Hello, %s\n", name)
	})

	r.POST("/login", func(c *gee.Context) {
		account := c.PostForm("username")
		password := c.PostForm("password")
		c.String(http.StatusOK, "login successfully! account: %s, password: %s\n", account, password)
	})

	r.GET("/user", func(c *gee.Context) {
		c.JSON(http.StatusOK, gee.H{
			"name": "tom",
			"age":  18,
		})
	})

	r.Run("9999")
}