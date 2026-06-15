package stackoverflow

import "time"

// Question is the record emitted for question listings and search results.
type Question struct {
	QuestionID   int       `json:"question_id"   kit:"id"`
	Title        string    `json:"title"`
	Score        int       `json:"score"`
	AnswerCount  int       `json:"answer_count"`
	IsAnswered   bool      `json:"is_answered"`
	Tags         []string  `json:"tags"`
	Link         string    `json:"link"          table:"url,url"`
	ViewCount    int       `json:"view_count"`
	CreationDate time.Time `json:"creation_date"`
	OwnerName    string    `json:"owner_name"`
}

// Answer is the record emitted for answers on a question.
type Answer struct {
	AnswerID     int       `json:"answer_id"     kit:"id"`
	QuestionID   int       `json:"question_id"`
	Score        int       `json:"score"`
	IsAccepted   bool      `json:"is_accepted"`
	BodyMarkdown string    `json:"body_markdown" kit:"body"`
	CreationDate time.Time `json:"creation_date"`
	OwnerName    string    `json:"owner_name"`
}

// Tag is the record emitted for tag listings.
type Tag struct {
	Name        string `json:"name"         kit:"id"`
	Count       int    `json:"count"`
	HasSynonyms bool   `json:"has_synonyms"`
	IsModerator bool   `json:"is_moderator"`
}

// User is the record emitted for user profile lookups.
type User struct {
	UserID        int       `json:"user_id"        kit:"id"`
	DisplayName   string    `json:"display_name"`
	Reputation    int       `json:"reputation"`
	Location      string    `json:"location"`
	CreationDate  time.Time `json:"creation_date"`
	Link          string    `json:"link"           table:"url,url"`
	AnswerCount   int       `json:"answer_count"`
	QuestionCount int       `json:"question_count"`
}

// wire types: private structs that map 1:1 to the API JSON.

type wireOwner struct {
	DisplayName string `json:"display_name"`
}

type wireQuestion struct {
	QuestionID   int       `json:"question_id"`
	Title        string    `json:"title"`
	Score        int       `json:"score"`
	AnswerCount  int       `json:"answer_count"`
	IsAnswered   bool      `json:"is_answered"`
	Tags         []string  `json:"tags"`
	Link         string    `json:"link"`
	ViewCount    int       `json:"view_count"`
	CreationDate int64     `json:"creation_date"`
	Owner        wireOwner `json:"owner"`
}

type wireAnswer struct {
	AnswerID     int       `json:"answer_id"`
	QuestionID   int       `json:"question_id"`
	Score        int       `json:"score"`
	IsAccepted   bool      `json:"is_accepted"`
	BodyMarkdown string    `json:"body_markdown"`
	CreationDate int64     `json:"creation_date"`
	Owner        wireOwner `json:"owner"`
}

type wireTag struct {
	Name            string `json:"name"`
	Count           int    `json:"count"`
	HasSynonyms     bool   `json:"has_synonyms"`
	IsModeratorOnly bool   `json:"is_moderator_only"`
}

type wireUser struct {
	UserID        int    `json:"user_id"`
	DisplayName   string `json:"display_name"`
	Reputation    int    `json:"reputation"`
	Location      string `json:"location"`
	CreationDate  int64  `json:"creation_date"`
	Link          string `json:"link"`
	AnswerCount   int    `json:"answer_count"`
	QuestionCount int    `json:"question_count"`
}

func toQuestion(w wireQuestion) Question {
	return Question{
		QuestionID:   w.QuestionID,
		Title:        w.Title,
		Score:        w.Score,
		AnswerCount:  w.AnswerCount,
		IsAnswered:   w.IsAnswered,
		Tags:         w.Tags,
		Link:         w.Link,
		ViewCount:    w.ViewCount,
		CreationDate: time.Unix(w.CreationDate, 0).UTC(),
		OwnerName:    w.Owner.DisplayName,
	}
}

func toAnswer(w wireAnswer) Answer {
	return Answer{
		AnswerID:     w.AnswerID,
		QuestionID:   w.QuestionID,
		Score:        w.Score,
		IsAccepted:   w.IsAccepted,
		BodyMarkdown: w.BodyMarkdown,
		CreationDate: time.Unix(w.CreationDate, 0).UTC(),
		OwnerName:    w.Owner.DisplayName,
	}
}

func toTag(w wireTag) Tag {
	return Tag{
		Name:        w.Name,
		Count:       w.Count,
		HasSynonyms: w.HasSynonyms,
		IsModerator: w.IsModeratorOnly,
	}
}

func toUser(w wireUser) User {
	return User{
		UserID:        w.UserID,
		DisplayName:   w.DisplayName,
		Reputation:    w.Reputation,
		Location:      w.Location,
		CreationDate:  time.Unix(w.CreationDate, 0).UTC(),
		Link:          w.Link,
		AnswerCount:   w.AnswerCount,
		QuestionCount: w.QuestionCount,
	}
}
