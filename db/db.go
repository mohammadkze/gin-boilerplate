package db

import (
	"fmt"
	"log"
	"os"

	"github.com/mohammadkze/gin-boilerplate/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	_redis "github.com/go-redis/redis/v7"
)

var dbConn *sqlx.DB

func NewPostgres(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	dbinfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode)

	return sqlx.Connect("postgres", dbinfo)
}

func NewRedis(cfg config.RedisConfig) (*_redis.Client, error) {
	client := _redis.NewClient(&_redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	_, err := client.Ping().Result()
	return client, err
}

func Init() {
	sslMode := "disable"
	if os.Getenv("SSL") == "TRUE" {
		sslMode = "require"
	}

	dbinfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_NAME"),
		sslMode,
	)

	var err error
	dbConn, err = sqlx.Connect("postgres", dbinfo)
	if err != nil {
		log.Fatal(err)
	}
}

func GetDB() *sqlx.DB {
	return dbConn
}

var RedisClient *_redis.Client

func InitRedis(selectDB ...int) {
	var redisHost = os.Getenv("REDIS_HOST")
	var redisPassword = os.Getenv("REDIS_PASSWORD")

	redisDB := 0
	if len(selectDB) > 0 {
		redisDB = selectDB[0]
	}

	RedisClient = _redis.NewClient(&_redis.Options{
		Addr:     redisHost,
		Password: redisPassword,
		DB:       redisDB,
	})
}

func GetRedis() *_redis.Client {
	return RedisClient
}
