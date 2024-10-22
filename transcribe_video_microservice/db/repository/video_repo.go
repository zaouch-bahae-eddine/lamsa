package repository

import (
	"database/sql"
	"transcribe_video_microservice/db/model"
)

type VideoRepoInterface interface {
	GetVideoById(videoId int) (model.Videos, error)
}

type VideoRepo struct {
	db *sql.DB
}

func NewVideoRepo(db *sql.DB) VideoRepoInterface {
	return &VideoRepo{db: db}
}

func (v *VideoRepo) GetVideoById(videoId int) (model.Videos, error) {
	rows, err := v.db.Query("SELECT id, aws_key, user_id, name  FROM videos WHERE id = $1", videoId)
	if err != nil {
		return model.Videos{}, err
	}
	defer rows.Close()
	var video model.Videos
	for rows.Next() {
		err := rows.Scan(&video.ID, &video.AwsKey, &video.UserId, &video.Name)
		if err != nil {
			return model.Videos{}, err
		}
	}
	return video, nil
}
