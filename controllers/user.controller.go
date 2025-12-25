package controllers

import (
	"backend/database"
	model "backend/models"
	"backend/utils"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	HashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(HashPassword), nil
}

var userCollection *mongo.Collection = database.OpenCollection("users")

func RegisterUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user model.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json provided", "details": err.Error()})

			return
		}

		validate := validator.New()

		if err := validate.Struct(user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json provided", "details": err.Error()})

			return
		}

		hashedPassword, err := HashPassword(user.Password)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to hash password"})

			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)

		defer cancel()

		count, err := userCollection.CountDocuments(ctx, bson.M{"email": user.Email})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "field check exsiting user"})

			return
		}

		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "user already exisits"})

			return
		}

		user.UserID = bson.NewObjectID().Hex()
		user.CreatedAT = time.Now()
		user.UpdatedAt = time.Now()
		user.Password = hashedPassword

		resuts, err := userCollection.InsertOne(ctx, user)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "field to create user"})

			return
		}

		c.JSON(http.StatusCreated, resuts)
	}
}

func LoginUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin model.UserLogin

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalide input data"})
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 200*time.Second)

		defer cancel()

		var foundUser model.User

		err := userCollection.FindOne(ctx, bson.M{"email": userLogin.Email}).Decode(&foundUser)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})

			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(userLogin.Password))

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		}

		token, refreshToken, err := utils.GenerateAllTokens(foundUser.Email, foundUser.FirstName, foundUser.Role, foundUser.Role, foundUser.UserID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Faild to generate token"})
		}

		err = utils.UpdateAllTokens(foundUser.UserID, token, refreshToken)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "faild to save token"})
		}

		c.JSON(http.StatusOK, model.UserResponse{
			UserId:          foundUser.UserID,
			FirstName:       foundUser.FirstName,
			LastName:        foundUser.Role,
			Role:            foundUser.Role,
			Email:           foundUser.Role,
			FavouriteGenres: foundUser.FaviriteGenres,
			Token:           token,
			RefreshToken:    refreshToken,
		})

	}
}
