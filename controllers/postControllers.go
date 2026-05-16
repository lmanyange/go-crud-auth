package controllers

import (
	"go-crud/initializers"
	"go-crud/models"

	"github.com/gin-gonic/gin"
)

func Home(c *gin.Context) {
	c.String(200, "Welcome to the Home Page")
}

func PostsIndex(c *gin.Context) {
	var posts []models.Post
	initializers.DB.Find(&posts)
	c.JSON(200, gin.H{
		"message": "Posts retrieved successfully",
		"posts":   posts,
	})
}

func PostsShow(c *gin.Context) {
	//Get id off url
	id := c.Param("id")

	var post models.Post
	result := initializers.DB.First(&post, id)

	if result.Error != nil {
		c.JSON(404, gin.H{
			"error": "Post not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "Post retrieved successfully",
		"post":    post,
	})
}

func PostsUpdate(c *gin.Context) {
	//Get id off url
	id := c.Param("id")

	var post models.Post
	result := initializers.DB.First(&post, id)

	if result.Error != nil {
		c.JSON(404, gin.H{
			"error": "Post not found",
		})
		return
	}

	//Get data off req body
	var body struct {
		Title string
		Body  string
	}

	if err := c.Bind(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	post.Title = body.Title
	post.Body = body.Body

	initializers.DB.Model(&post).Updates(post)

	c.JSON(200, gin.H{
		"message": "Post updated successfully",
		"post":    post,
	})
}

func PostsDelete(c *gin.Context) {
	//Get id off url
	id := c.Param("id")

	var post models.Post
	result := initializers.DB.First(&post, id)

	if result.Error != nil {
		c.JSON(404, gin.H{
			"error": "Post not found",
		})
		return
	}

	initializers.DB.Delete(&post)

	c.JSON(200, gin.H{
		"message": "Post deleted successfully",
	})
}

func PostsCreate(c *gin.Context) {
	//Get data off req body
	var body struct {
		Title string
		Body  string
	}

	if err := c.Bind(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	//Create a post
	post := models.Post{Title: body.Title, Body: body.Body}

	result := initializers.DB.Create(&post) // pass pointer of data to Create

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}
	//Return it
	c.JSON(200, gin.H{
		"message": "post created successfully",
		"post":    post,
	})
}
