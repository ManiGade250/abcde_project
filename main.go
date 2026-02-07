package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

type User struct {
    ID       uint   `gorm:"primaryKey"`
    Username string `gorm:"unique"`
    Password string
    Token    string
}

type Item struct {
    ID   uint   `gorm:"primaryKey"`
    Name string
}

type Cart struct {
    ID     uint `gorm:"primaryKey"`
    UserID uint
    Items  []Item `gorm:"many2many:cart_items;"`
}

type Order struct {
    ID     uint `gorm:"primaryKey"`
    UserID uint
}

var db *gorm.DB

func main() {
    database, _ := gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
    db = database
    db.AutoMigrate(&User{}, &Item{}, &Cart{}, &Order{})

    db.FirstOrCreate(&Item{Name: "Item A"})
    db.FirstOrCreate(&Item{Name: "Item B"})
    db.FirstOrCreate(&Item{Name: "Item C"})

    r := gin.Default()
    r.POST("/users", signup)
    r.POST("/users/login", login)
    r.GET("/items", listItems)
    r.POST("/carts", auth, addToCart)
    r.POST("/orders", auth, placeOrder)
    r.Run(":8080")
}

func signup(c *gin.Context) {
    var u User
    c.BindJSON(&u)
    db.Create(&u)
    c.JSON(http.StatusOK, gin.H{"message": "User created"})
}

func login(c *gin.Context) {
    var req User
    var u User
    c.BindJSON(&req)
    if err := db.Where("username=? AND password=?", req.Username, req.Password).First(&u).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    u.Token = "token-" + u.Username
    db.Save(&u)
    c.JSON(http.StatusOK, gin.H{"token": u.Token})
}

func auth(c *gin.Context) {
    token := c.GetHeader("Authorization")
    var u User
    if err := db.Where("token=?", token).First(&u).Error; err != nil {
        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    c.Set("user", u)
    c.Next()
}

func listItems(c *gin.Context) {
    var items []Item
    db.Find(&items)
    c.JSON(http.StatusOK, items)
}

func addToCart(c *gin.Context) {
    user := c.MustGet("user").(User)
    var body struct{ ItemID uint }
    c.BindJSON(&body)

    var cart Cart
    db.FirstOrCreate(&cart, Cart{UserID: user.ID})

    var item Item
    db.First(&item, body.ItemID)
    db.Model(&cart).Association("Items").Append(&item)

    c.JSON(http.StatusOK, gin.H{"message": "Item added to cart"})
}

func placeOrder(c *gin.Context) {
    user := c.MustGet("user").(User)
    db.Create(&Order{UserID: user.ID})
    c.JSON(http.StatusOK, gin.H{"message": "Order successful"})
}
