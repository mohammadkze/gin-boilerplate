package main

import (
	"log"
	"net/http"
	"os"
	"runtime"

	"github.com/mohammadkze/gin-boilerplate/controllers"
	"github.com/mohammadkze/gin-boilerplate/db"
	"github.com/mohammadkze/gin-boilerplate/forms"
	"github.com/mohammadkze/gin-boilerplate/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error: failed to load the env file")
	}

	if os.Getenv("ENV") == "PRODUCTION" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.SetTrustedProxies(nil)

	binding.Validator = new(forms.DefaultValidator)

	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())

	db.Init()
	db.InitRedis(1)

	v1 := r.Group("/v1")
	{
		user := new(controllers.UserController)
		v1.POST("/user/login", user.Login)
		v1.POST("/user/register", user.Register)
		v1.GET("/user/logout", middleware.TokenAuth(), user.Logout)

		auth := new(controllers.AuthController)
		v1.POST("/token/refresh", auth.Refresh)

		article := new(controllers.ArticleController)
		v1.POST("/article", middleware.TokenAuth(), article.Create)
		v1.GET("/articles", middleware.TokenAuth(), article.All)
		v1.GET("/article/:id", middleware.TokenAuth(), article.One)
		v1.PUT("/article/:id", middleware.TokenAuth(), article.Update)
		v1.DELETE("/article/:id", middleware.TokenAuth(), article.Delete)
	}

	r.LoadHTMLGlob("./public/html/*")
	r.Static("/public", "./public")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"ginBoilerplateVersion": "v3.0",
			"goVersion":             runtime.Version(),
		})
	})

	r.NoRoute(func(c *gin.Context) {
		c.HTML(404, "404.html", gin.H{})
	})

	port := os.Getenv("PORT")
	log.Printf("\n\n PORT: %s \n ENV: %s \n SSL: %s \n Version: %s \n\n", port, os.Getenv("ENV"), os.Getenv("SSL"), os.Getenv("API_VERSION"))

	if os.Getenv("SSL") == "TRUE" {
		r.RunTLS(":"+port, "./cert/myCA.cer", "./cert/myCA.key")
	} else {
		r.Run(":" + port)
	}
}
