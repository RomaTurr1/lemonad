package handlers

import (
	"github.com/gin-gonic/gin"
	"itstep-system/models"
	"itstep-system/services"
	"net/http"
	"strconv"
)

type Handler struct{ Service *services.Service }

func New(s *services.Service) *Handler { return &Handler{Service: s} }

func userID(c *gin.Context) uint { v, _ := c.Get("userID"); return v.(uint) }

func (h *Handler) Register(c *gin.Context) {
	var req struct{ Email, Password, FirstName, LastName string }
	if c.ShouldBindJSON(&req) != nil || req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email и password обязательны"})
		return
	}
	user, token, err := h.Service.Register(req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user, "token": token})
}

func (h *Handler) Login(c *gin.Context) {
	var req struct{ Email, Password string }
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
		return
	}
	user, token, err := h.Service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "неверный email или пароль"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
}

func (h *Handler) Me(c *gin.Context) {
	var user models.User
	h.Service.Repo.DB.Preload("Posts").First(&user, userID(c))
	c.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var req models.User
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
		return
	}
	var user models.User
	h.Service.Repo.DB.First(&user, userID(c))
	user.FirstName, user.LastName, user.GroupName = req.FirstName, req.LastName, req.GroupName
	user.Course, user.Direction, user.AvatarURL = req.Course, req.Direction, req.AvatarURL
	user.Bio, user.Interests = req.Bio, req.Interests
	h.Service.Repo.DB.Save(&user)
	c.JSON(http.StatusOK, user)
}

func (h *Handler) ListUsers(c *gin.Context) {
	var users []models.User
	q := c.Query("q")
	db := h.Service.Repo.DB.Omit("password_hash")
	if q != "" {
		db = db.Where("first_name LIKE ? OR last_name LIKE ? OR email LIKE ?", "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}
	db.Find(&users)
	c.JSON(http.StatusOK, users)
}

func (h *Handler) CreatePost(c *gin.Context) {
	var req struct{ Content, ImageURL string }
	if c.ShouldBindJSON(&req) != nil || req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "текст поста обязателен"})
		return
	}
	post := models.Post{UserID: userID(c), Content: req.Content, ImageURL: req.ImageURL}
	h.Service.Repo.DB.Create(&post)
	c.JSON(http.StatusCreated, post)
}

func (h *Handler) ListPosts(c *gin.Context) {
	var posts []models.Post
	h.Service.Repo.DB.Preload("User").Preload("Comments.User").Preload("Reactions").Order("created_at desc").Find(&posts)
	c.JSON(http.StatusOK, posts)
}

func (h *Handler) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	var post models.Post
	if h.Service.Repo.DB.First(&post, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "пост не найден"})
		return
	}
	if post.UserID != userID(c) && c.GetString("role") != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "можно менять только свой пост"})
		return
	}
	var req struct{ Content string }
	c.ShouldBindJSON(&req)
	post.Content = req.Content
	h.Service.Repo.DB.Save(&post)
	c.JSON(http.StatusOK, post)
}

func (h *Handler) DeletePost(c *gin.Context) {
	id := c.Param("id")
	var post models.Post
	if h.Service.Repo.DB.First(&post, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "пост не найден"})
		return
	}
	if post.UserID != userID(c) && c.GetString("role") != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "можно удалить только свой пост"})
		return
	}
	h.Service.Repo.DB.Delete(&post)
	c.JSON(http.StatusOK, gin.H{"message": "пост удален"})
}

func (h *Handler) CommentPost(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Param("id"))
	var req struct{ Text string }
	if c.ShouldBindJSON(&req) != nil || req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "комментарий пустой"})
		return
	}
	comment := models.Comment{PostID: uint(pid), UserID: userID(c), Text: req.Text}
	h.Service.Repo.DB.Create(&comment)
	c.JSON(http.StatusCreated, comment)
}

func (h *Handler) ReactPost(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Param("id"))
	var req struct{ Type string }
	if req.Type == "" {
		req.Type = "like"
	}
	c.ShouldBindJSON(&req)
	reaction := models.Reaction{PostID: uint(pid), UserID: userID(c), Type: req.Type}
	h.Service.Repo.DB.Where("post_id=? AND user_id=?", pid, userID(c)).Delete(&models.Reaction{})
	h.Service.Repo.DB.Create(&reaction)
	c.JSON(http.StatusCreated, reaction)
}

func (h *Handler) SendFriendRequest(c *gin.Context) {
	to, _ := strconv.Atoi(c.Param("id"))
	if uint(to) == userID(c) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "нельзя добавить себя"})
		return
	}
	fr := models.FriendRequest{FromUserID: userID(c), ToUserID: uint(to), Status: models.FriendPending}
	h.Service.Repo.DB.Create(&fr)
	c.JSON(http.StatusCreated, fr)
}

func (h *Handler) MyFriendRequests(c *gin.Context) {
	var reqs []models.FriendRequest
	h.Service.Repo.DB.Where("to_user_id=? AND status=?", userID(c), models.FriendPending).Find(&reqs)
	c.JSON(http.StatusOK, reqs)
}

func (h *Handler) AnswerFriendRequest(c *gin.Context) {
	var fr models.FriendRequest
	if h.Service.Repo.DB.First(&fr, c.Param("id")).Error != nil || fr.ToUserID != userID(c) {
		c.JSON(http.StatusNotFound, gin.H{"error": "заявка не найдена"})
		return
	}
	var req struct{ Accept bool }
	c.ShouldBindJSON(&req)
	if req.Accept {
		fr.Status = models.FriendAccepted
		h.Service.Repo.DB.Create(&models.Friendship{UserID: fr.FromUserID, FriendID: fr.ToUserID})
		h.Service.Repo.DB.Create(&models.Friendship{UserID: fr.ToUserID, FriendID: fr.FromUserID})
	} else {
		fr.Status = models.FriendRejected
	}
	h.Service.Repo.DB.Save(&fr)
	c.JSON(http.StatusOK, fr)
}

func (h *Handler) Friends(c *gin.Context) {
	var links []models.Friendship
	h.Service.Repo.DB.Where("user_id=?", userID(c)).Find(&links)
	ids := []uint{}
	for _, l := range links {
		ids = append(ids, l.FriendID)
	}
	var users []models.User
	h.Service.Repo.DB.Find(&users, ids)
	c.JSON(http.StatusOK, users)
}

func (h *Handler) RemoveFriend(c *gin.Context) {
	fid, _ := strconv.Atoi(c.Param("id"))
	h.Service.Repo.DB.Where("user_id=? AND friend_id=?", userID(c), fid).Delete(&models.Friendship{})
	h.Service.Repo.DB.Where("user_id=? AND friend_id=?", fid, userID(c)).Delete(&models.Friendship{})
	c.JSON(http.StatusOK, gin.H{"message": "друг удален"})
}

func (h *Handler) SendMessage(c *gin.Context) {
	to, _ := strconv.Atoi(c.Param("id"))
	var req struct{ Text string }
	if c.ShouldBindJSON(&req) != nil || req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "сообщение пустое"})
		return
	}
	msg := models.Message{FromUserID: userID(c), ToUserID: uint(to), Text: req.Text}
	h.Service.Repo.DB.Create(&msg)
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) Dialog(c *gin.Context) {
	other, _ := strconv.Atoi(c.Param("id"))
	var msgs []models.Message
	h.Service.Repo.DB.Where("(from_user_id=? AND to_user_id=?) OR (from_user_id=? AND to_user_id=?)", userID(c), other, other, userID(c)).Order("created_at asc").Find(&msgs)
	c.JSON(http.StatusOK, msgs)
}

func (h *Handler) ListClubs(c *gin.Context) {
	var clubs []models.Club
	h.Service.Repo.DB.Find(&clubs)
	c.JSON(http.StatusOK, clubs)
}
func (h *Handler) JoinClub(c *gin.Context) {
	cid, _ := strconv.Atoi(c.Param("id"))
	cm := models.ClubMember{ClubID: uint(cid), UserID: userID(c)}
	h.Service.Repo.DB.FirstOrCreate(&cm, cm)
	c.JSON(http.StatusOK, cm)
}
func (h *Handler) CreateClub(c *gin.Context) {
	var club models.Club
	if c.ShouldBindJSON(&club) != nil {
		c.JSON(400, gin.H{"error": "bad json"})
		return
	}
	h.Service.Repo.DB.Create(&club)
	c.JSON(201, club)
}
func (h *Handler) UpdateClub(c *gin.Context) {
	var club models.Club
	if h.Service.Repo.DB.First(&club, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.ShouldBindJSON(&club)
	h.Service.Repo.DB.Save(&club)
	c.JSON(200, club)
}
func (h *Handler) DeleteClub(c *gin.Context) {
	h.Service.Repo.DB.Delete(&models.Club{}, c.Param("id"))
	c.JSON(200, gin.H{"message": "клуб удален"})
}

func (h *Handler) ListNews(c *gin.Context) {
	var news []models.News
	h.Service.Repo.DB.Order("created_at desc").Find(&news)
	c.JSON(http.StatusOK, news)
}
func (h *Handler) CreateNews(c *gin.Context) {
	var news models.News
	if c.ShouldBindJSON(&news) != nil {
		c.JSON(400, gin.H{"error": "bad json"})
		return
	}
	h.Service.Repo.DB.Create(&news)
	c.JSON(201, news)
}
func (h *Handler) UpdateNews(c *gin.Context) {
	var news models.News
	if h.Service.Repo.DB.First(&news, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.ShouldBindJSON(&news)
	h.Service.Repo.DB.Save(&news)
	c.JSON(200, news)
}
func (h *Handler) DeleteNews(c *gin.Context) {
	h.Service.Repo.DB.Delete(&models.News{}, c.Param("id"))
	c.JSON(200, gin.H{"message": "новость удалена"})
}

func (h *Handler) Navigation(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"clubs":      "Список кружков находится в разделе /clubs",
		"schedule":   "Расписание ищите в LMS ITSTEP или у куратора группы",
		"admin":      "По документам обращайтесь к администратору колледжа",
		"teachers":   "Преподавателей можно найти через поиск пользователей",
		"activities": "Активности публикуются в новостях и клубах",
	})
}

func (h *Handler) Search(c *gin.Context) {
	q := "%" + c.Query("q") + "%"
	var users []models.User
	var posts []models.Post
	var clubs []models.Club
	var news []models.News
	h.Service.Repo.DB.Where("first_name LIKE ? OR last_name LIKE ? OR email LIKE ?", q, q, q).Find(&users)
	h.Service.Repo.DB.Where("content LIKE ?", q).Find(&posts)
	h.Service.Repo.DB.Where("name LIKE ? OR description LIKE ?", q, q).Find(&clubs)
	h.Service.Repo.DB.Where("title LIKE ? OR content LIKE ?", q, q).Find(&news)
	c.JSON(http.StatusOK, gin.H{"users": users, "posts": posts, "clubs": clubs, "news": news})
}

func (h *Handler) AdminUsers(c *gin.Context) {
	var users []models.User
	h.Service.Repo.DB.Find(&users)
	c.JSON(200, users)
}
func (h *Handler) AdminDeleteUser(c *gin.Context) {
	h.Service.Repo.DB.Delete(&models.User{}, c.Param("id"))
	c.JSON(200, gin.H{"message": "пользователь удален"})
}
