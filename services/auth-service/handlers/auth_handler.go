package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/guddu/cart-nest/services/auth-service/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func Register(db *pgxpool.Pool) gin.HandlerFunc {

	return func(c *gin.Context) {

		var request RegisterRequest

		// 1. Validate request
		if err := c.ShouldBindJSON(&request); err != nil {
			log.Printf("[Auth Register] Validation failed: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid request payload",
				"details": err.Error(),
			})
			return
		}

		// 2. Hash password
		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(request.Password),
			bcrypt.DefaultCost,
		)

		if err != nil {
			log.Printf("[Auth Register] Password hashing failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to hash password",
			})
			return
		}

		// 3. Create user in database
		user, err := repository.CreateUser(
			db,
			request.Email,
			string(passwordHash),
		)

		if err != nil {
			log.Printf("[Auth Register] Database insert error for email %s: %v", request.Email, err)
			
			// Handle duplicate key error for email unique constraint
			if strings.Contains(err.Error(), "duplicate key value") || strings.Contains(err.Error(), "23505") {
				c.JSON(http.StatusConflict, gin.H{
					"error": "user with this email already exists",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create user",
			})
			return
		}

		log.Printf("[Auth Register] User created successfully: ID=%d, Email=%s", user.ID, user.Email)

		// 4. Return response
		c.JSON(http.StatusCreated, gin.H{
			"message": "user registered successfully",
			"user": gin.H{
				"id":    user.ID,
				"email": user.Email,
				"role":  user.Role,
			},
		})
	}
}