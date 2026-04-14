package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db *gorm.DB
)

type Todo struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
}

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"` // "-" คือไม่ส่งรหัสผ่านออกไปใน JSON
}

func goDotEnvVariable(key string) string {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	return os.Getenv(key)
}

func Register(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if c.Bind(&body) != nil {
		c.JSON(400, gin.H{"error": "ข้อมูลไม่ครบ"})
		return
	}

	//hash รหัส
	hash, _ := bcrypt.GenerateFromPassword([]byte(body.Password), 10)

	user := User{Username: body.Username, Password: string(hash)}
	result := db.Create(&user)

	if result.Error != nil {
		c.JSON(400, gin.H{"error": "ชื่อนี้มีคนใช้เเล้ว"})
		return
	}

	c.JSON(200, gin.H{"message": "สมัครสำเร็จ"})
}

var dotenv = goDotEnvVariable("SECRET_PUBLIC_KEY")
var jwtSecret = []byte(dotenv)

func Login(c *gin.Context) {

	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	c.Bind(&body)

	var user User
	db.First(&user, "username = ?", body.Username)

	//เช็ครหัส
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
	if err != nil {
		c.JSON(401, gin.H{"error": "รหัสผ่าน หรือชื่อผู้ใช้ไม่ถูก"})
		return
	}

	//สร้าง token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(), // หมดอายุใน 24 ชม.
	})

	tokenString, _ := token.SignedString(jwtSecret)

	c.JSON(200, gin.H{"token": tokenString, "show": "text"})
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "กรุณา Login"})
			return
		}

		// ตัด Bearer  หน้าคีร์ยออก
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || token == nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Token ไม่ถูกต้อง หรือหมดอายุเเล้ว"})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			c.Set("userId", claims["sub"]) // เก็บ ID ไว้ใช้ต่อใน API อื่นๆ
			c.Next()
		} else {
			c.AbortWithStatus(401) // ไม่ให้ผ่าน!
		}
	}
}

func QueryTodo(c *gin.Context) {
	// ดึงข้อมูลทั้งหมดจากตาราง todos ที่ ตรงกับ id นั้น
	var todos Todo
	id := c.Param("id")
	if err := db.Find(&todos, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "หาข้อมูล ID นี้ไม่เจอเลยค่ะ เอเธนส์~"})
		return
	}
	c.JSON(200, todos)
}

// ส่วนของการเพิ่มข้อมูล (Create)
func CreateTodo(c *gin.Context) {
	var newTodo Todo

	// 1. รับข้อมูล JSON จาก Request Body มาใส่ในตัวแปร newTodo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(400, gin.H{"error": "ข้อมูลที่ส่งมาไม่ถูกต้องนะ เหมียว!"})
		return
	}

	// 2. สั่ง GORM ให้บันทึกข้อมูลลงในตาราง todos
	result := db.Create(&newTodo)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "เกิดข้อผิดพลาดตอนบันทึกข้อมูลค่ะ เหมียว~"})
		return
	}
	// 3. ส่งข้อมูลที่บันทึกสำเร็จกลับไปให้ User ดู (Status 201 Created)
	c.JSON(201, newTodo)
}

// ส่วนเเก้ไขข้อมูล
func EditTodo(c *gin.Context) {
	id := c.Param("id")
	var todo Todo

	//query หาข้อมูลว่ามีไหม
	if err := db.First(&todo, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "หาไม่เจอค่ะ เหมียว~"})
		return
	}

	// 2. รับข้อมูล JSON ใหม่มา Update ทับข้อมูลเดิม
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(400, gin.H{"error": "ข้อมูลที่ส่งมาไม่ถูกต้องนะ เหมียว!"})
		return
	}

	// 3. บันทึกการเปลี่ยนแปลงลง Database
	db.Save(&todo)
	c.JSON(200, todo)
}

// ส่วนลบที่ลบข้อมูล
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")

	//สั่งลบ id ที่ตรงกัน
	result := db.Delete(&Todo{}, id)

	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "ไม่พบรายการที่จะลบค่ะ เหมียว~"})
		return
	}
	c.JSON(200, gin.H{"message": "ลบรายการเรียบร้อยแล้ว เหมียว!"})
}

func main() {
	// ข้อมูลการเชื่อมต่อ (ให้ตรงกับใน Docker Compose)
	var err error
	var database = goDotEnvVariable("SECRET_DATABASE_KEY")

	dsn := database

	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("เชื่อมต่อ Database ล้มเหลว! เหมียว~", err)
		return
	}

	fmt.Println("เชื่อมต่อ Database สำเร็จแล้ว! เหมียว!")
	_ = db // เก็บไว้ใช้งานต่อในขั้นตอนถัดไป

	r := gin.Default()
	r.Use(cors.Default())

	r.POST("/register", Register)
	r.POST("/login", Login)

	r.GET("/todos", func(c *gin.Context) {
		var todos []Todo
		db.Find(&todos) // ดึงข้อมูลทั้งหมดจากตาราง todos
		c.JSON(200, todos)
	})

	// กลุ่ม API ที่ต้อง Login ก่อนถึงจะเข้าได้
	authorized := r.Group("/")
	authorized.Use(AuthMiddleware())
	{
		authorized.GET("/todos/edit/:id", QueryTodo)
		authorized.POST("/todos", CreateTodo)
		authorized.PUT("/todos/:id", EditTodo)
		authorized.DELETE("/todos/:id", DeleteTodo)
	}

	r.Run(":8080")
}
