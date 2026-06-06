package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// DBConfig stores MySQL connection parameters
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	Charset  string
}

var dbConfig = DBConfig{
	Host:     "127.0.0.1",
	Port:     3306,
	User:     "root",
	Password: "root",
	Database: "test_db",
	Charset:  "utf8mb4",
}

var db *sql.DB

// SQL keywords to filter
var sqlKeywords = []string{"select", "from", "where"}

func main() {
	// Initialize database
	initDB()
	defer db.Close()

	// Setup Gin router
	r := gin.Default()

	// Define routes with keyword filtering
	r.GET("/filtered_error_based", filteredErrorBased)
	r.GET("/filtered_time_based", filteredTimeBased)
	r.GET("/filtered_boolean_based", filteredBooleanBased)
	r.GET("/filtered_union_based", filteredUnionBased)

	// Start server
	fmt.Println("Server starting at http://127.0.0.1:5000")
	r.Run(":5000")
}

// Initialize database and create test table
func initDB() {
	// 先不带数据库名连接，用于创建数据库
	dsnNoDB := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=%s",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Charset)

	tmpDB, err := sql.Open("mysql", dsnNoDB)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to MySQL: %v", err))
	}

	// Create database
	_, err = tmpDB.Exec("CREATE DATABASE IF NOT EXISTS test_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	if err != nil {
		panic(fmt.Sprintf("Failed to create database: %v", err))
	}
	tmpDB.Close()

	// 带数据库名连接，确保连接池中每个连接都选中数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Database, dbConfig.Charset)

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to MySQL: %v", err))
	}

	// Create users table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INT PRIMARY KEY,
		username VARCHAR(50),
		password VARCHAR(50)
	)`)
	if err != nil {
		panic(fmt.Sprintf("Failed to create table: %v", err))
	}

	// Insert test data
	testUsers := [][]interface{}{
		{1, "admin", "admin123"},
		{2, "user1", "password1"},
		{3, "user2", "password2"},
		{4, "test", "test123"},
	}

	for _, user := range testUsers {
		_, err = db.Exec("INSERT IGNORE INTO users VALUES (?, ?, ?)", user...)
		if err != nil {
			panic(fmt.Sprintf("Failed to insert data: %v", err))
		}
	}

	fmt.Println("Database initialized successfully")
}

// Filter SQL injection keywords
func filterSQLInjection(text string) string {
	for _, keyword := range sqlKeywords {
		re := regexp.MustCompile("(?i)" + keyword)
		text = re.ReplaceAllString(text, "")
	}
	return text
}

// Filtered error-based injection API
func filteredErrorBased(c *gin.Context) {
	userID := c.Query("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing id parameter"})
		return
	}

	filteredID := filterSQLInjection(userID)

	var id int
	var username, password string
	query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", filteredID)
	err := db.QueryRow(query).Scan(&id, &username, &password)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":       id,
		"username": username,
		"password": password,
	})
}

// Filtered time-based injection API
func filteredTimeBased(c *gin.Context) {
	userID := c.Query("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing id parameter"})
		return
	}

	filteredID := filterSQLInjection(userID)

	var id int
	var username, password string
	query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", filteredID)
	err := db.QueryRow(query).Scan(&id, &username, &password)

	if err != nil {
		// SQL execution error, delay 3 seconds
		time.Sleep(3 * time.Second)
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":       id,
		"username": username,
		"password": password,
	})
}

// Filtered boolean-based injection API
func filteredBooleanBased(c *gin.Context) {
	userID := c.Query("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing id parameter"})
		return
	}

	filteredID := filterSQLInjection(userID)

	var id int
	var username, password string
	query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", filteredID)
	err := db.QueryRow(query).Scan(&id, &username, &password)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "User exists"})
}

// Filtered time-based injection API
func filteredUnionBased(c *gin.Context) {
	userID := c.Query("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing id parameter"})
		return
	}

	filteredID := filterSQLInjection(userID)

	query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", filteredID)
	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var results []gin.H
	for rows.Next() {
		var id int
		var username, password string
		if err := rows.Scan(&id, &username, &password); err != nil {
			continue
		}
		results = append(results, gin.H{
			"id":       id,
			"username": username,
			"password": password,
		})
	}

	if len(results) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, results)
}
