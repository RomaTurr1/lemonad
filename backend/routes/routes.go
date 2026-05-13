package routes

import (
	"github.com/gin-gonic/gin"
	"itstep-system/handlers"
	"itstep-system/middleware"
)

func Setup(r *gin.Engine, h *handlers.Handler, secret string) {
	api := r.Group("/api")
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.GET("/posts", h.ListPosts)
	api.GET("/clubs", h.ListClubs)
	api.GET("/news", h.ListNews)
	api.GET("/navigation", h.Navigation)
	api.GET("/search", h.Search)

	protected := api.Group("")
	protected.Use(middleware.Auth(secret))
	protected.GET("/me", h.Me)
	protected.PUT("/me", h.UpdateMe)
	protected.GET("/users", h.ListUsers)
	protected.POST("/posts", h.CreatePost)
	protected.PUT("/posts/:id", h.UpdatePost)
	protected.DELETE("/posts/:id", h.DeletePost)
	protected.POST("/posts/:id/comments", h.CommentPost)
	protected.POST("/posts/:id/reactions", h.ReactPost)
	protected.POST("/friends/request/:id", h.SendFriendRequest)
	protected.GET("/friends/requests", h.MyFriendRequests)
	protected.POST("/friends/requests/:id", h.AnswerFriendRequest)
	protected.GET("/friends", h.Friends)
	protected.DELETE("/friends/:id", h.RemoveFriend)
	protected.POST("/messages/:id", h.SendMessage)
	protected.GET("/messages/:id", h.Dialog)
	protected.POST("/clubs/:id/join", h.JoinClub)

	admin := protected.Group("/admin")
	admin.Use(middleware.AdminOnly())
	admin.GET("/users", h.AdminUsers)
	admin.DELETE("/users/:id", h.AdminDeleteUser)
	admin.POST("/clubs", h.CreateClub)
	admin.PUT("/clubs/:id", h.UpdateClub)
	admin.DELETE("/clubs/:id", h.DeleteClub)
	admin.POST("/news", h.CreateNews)
	admin.PUT("/news/:id", h.UpdateNews)
	admin.DELETE("/news/:id", h.DeleteNews)
}
