package model

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Movie struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	ImdbID      string        `bson:"imdb_id" json:"imdb_id" validate:"required"`
	Title       string        `bson:"title" json:"title" validate:"required,min=2,max=500"`
	PosterPath  string        `bson:"poster_path" json:"poster_path" validate:"required,url"`
	YoutbeId    string        `bson:"youtube_id" json:"youtube_id"`
	Genre       []Genre       `bson:"genre" json:"genre"`
	AdminReview string        `bson:"admin_review" json:"admin_review"`
	Ranking     Ranking       `bson:"ranking" json:"ranking"`
}

type Genre struct {
	GenreID   int    `bson:"genreId" json:"genreId"`
	GenreName string `bson:"genreName" json:"genreName"`
}

type Ranking struct {
	RankingValue int    `bson:"rankingValue" json:"rankingValue"`
	RankingName  string `bson:"rankingName" json:"rankingName"`
}
