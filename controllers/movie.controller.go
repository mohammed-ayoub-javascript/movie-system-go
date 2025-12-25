package controllers

import (
	"backend/database"
	model "backend/models"
	"context"
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var moviesCollection *mongo.Collection= database.OpenCollection("movies")
var validate = validator.New()

func GetMovies() gin.HandlerFunc{
	return func (c *gin.Context) {
      ctx , cancel := context.WithTimeout(context.Background(), 100* time.Second)

	  defer cancel()
	  

	  var movies[]model.Movie 

	  cursor , err := moviesCollection.Find(ctx , bson.M{})

	  if err != nil {
		c.JSON(http.StatusInternalServerError , gin.H{"error" : "error occured while listing movies"})
		
	  }

	  defer cursor.Close(ctx)

	  if err = cursor.All(ctx , &movies); err != nil {
		c.JSON(http.StatusInternalServerError , gin.H{"error" : "error occured while listing movies"})
		
	  }

	  c.JSON(http.StatusOK , movies)
	}
}

func GetMovie() gin.HandlerFunc {
	return func (c *gin.Context){
     ctx, cancel := context.WithTimeout(context.Background() , 100*time.Second)

	 defer cancel()

	 var movieId = c.Param("imbd_id")
	 

	 if movieId == "" {
		c.JSON(http.StatusBadRequest , gin.H{"error" : "moveie id is required"})

		return
	 }

	 var movie model.Movie

	 err := moviesCollection.FindOne(ctx , bson.M{"imdb_id" : movieId}).Decode(&movie)
  
	 if err != nil {
		c.JSON(http.StatusInternalServerError , gin.H{"error:" : "error occured while fetching the movie"})

		return
	 }

	 c.JSON(http.StatusOK , movie)
	}
}

func AddMovie() gin.HandlerFunc {
	return func (c *gin.Context) {
		ctx , cancel := context.WithTimeout(context.Background() , 100*time.Second)

		defer cancel()

		var movie model.Movie 

		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest , gin.H{"error" : "bad request"})
			return 
		}

		if err:= validate.Struct(movie); err != nil {
			c.JSON(http.StatusBadRequest , gin.H{"error" : "validation failed" , "details" : err.Error()})

			return
		}

	   resaults, err := moviesCollection.InsertOne(ctx , movie)

	   if err != nil {
		c.JSON(http.StatusInternalServerError , gin.H{"error" : "error occured while inserting the movie"})
	   }

	   c.JSON(http.StatusOK , resaults)
		
	}
}