package model

import "time"

type User struct {
	ID        int64     `json:"id" db:"id"`
	OpenID    string    `json:"openid" db:"openid"`
	UnionID   string    `json:"unionid,omitempty" db:"unionid"`
	Nickname  string    `json:"nickname" db:"nickname"`
	Avatar    string    `json:"avatar" db:"avatar"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Species struct {
	ID            int64  `json:"id" db:"id"`
	Name          string `json:"name" db:"name"`
	Category      string `json:"category" db:"category"`
	Family        string `json:"family" db:"family"`
	WaterDays     int    `json:"water_days" db:"water_days"`
	FertilizeDays int    `json:"fertilize_days" db:"fertilize_days"`
	RepotDays     int    `json:"repot_days" db:"repot_days"`
	Sunlight      string `json:"sunlight" db:"sunlight"`
	SummerTip     string `json:"summer_tip" db:"summer_tip"`
	Description   string `json:"description" db:"description"`
	Image         string `json:"image" db:"image"`
	IsCustom      bool   `json:"is_custom" db:"is_custom"`
	UserID        *int64 `json:"user_id,omitempty" db:"user_id"`
	// SeedName 是数据库生成列（仅参考品种取 name、自定义品种为 NULL），用于唯一约束去重，
	// 业务上不使用；这里声明是为了让 SELECT * 能被 sqlx 正确扫描。
	SeedName      *string   `json:"-" db:"seed_name"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type Plant struct {
	ID           int64      `json:"id" db:"id"`
	UserID       int64      `json:"user_id" db:"user_id"`
	SpeciesID    *int64     `json:"species_id,omitempty" db:"species_id"`
	Name         string     `json:"name" db:"name"`
	SpeciesName  string     `json:"species_name" db:"species_name"`
	PotSize      string     `json:"pot_size" db:"pot_size"`
	AcquiredAt   Date       `json:"acquired_at" db:"acquired_at"`
	Status       string     `json:"status" db:"status"`
	Location     string     `json:"location" db:"location"`
	Note         string     `json:"note" db:"note"`
	Avatar       string     `json:"avatar" db:"avatar"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	LastWatered  *time.Time `json:"last_watered,omitempty" db:"last_watered"`
	LastFertilized *time.Time `json:"last_fertilized,omitempty" db:"last_fertilized"`
}

type CareTask struct {
	ID        int64      `json:"id" db:"id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	PlantID   int64      `json:"plant_id" db:"plant_id"`
	Type      string     `json:"type" db:"type"`
	PlanTime  time.Time  `json:"plan_time" db:"plan_time"`
	DoneTime  *time.Time `json:"done_time,omitempty" db:"done_time"`
	Status    string     `json:"status" db:"status"`
	Note      string     `json:"note" db:"note"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type GrowthRecord struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	PlantID   int64     `json:"plant_id" db:"plant_id"`
	RecordAt  Date      `json:"record_at" db:"record_at"`
	Images    string    `json:"images" db:"images"`
	Height    float64   `json:"height" db:"height"`
	Width     float64   `json:"width" db:"width"`
	Note      string    `json:"note" db:"note"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Propagation struct {
	ID         int64      `json:"id" db:"id"`
	UserID     int64      `json:"user_id" db:"user_id"`
	PlantID    *int64     `json:"plant_id,omitempty" db:"plant_id"`
	Method     string     `json:"method" db:"method"`
	SpeciesName string    `json:"species_name" db:"species_name"`
	StartedAt  Date       `json:"started_at" db:"started_at"`
	Status     string     `json:"status" db:"status"`
	Images     string     `json:"images" db:"images"`
	Note       string     `json:"note" db:"note"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

type DiagnosisRule struct {
	ID          int64  `json:"id" db:"id"`
	Symptom     string `json:"symptom" db:"symptom"`
	Keywords    string `json:"keywords" db:"keywords"`
	Cause       string `json:"cause" db:"cause"`
	Suggestion  string `json:"suggestion" db:"suggestion"`
	Severity    string `json:"severity" db:"severity"`
}

type Post struct {
	ID         int64     `json:"id" db:"id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	PlantID    *int64    `json:"plant_id,omitempty" db:"plant_id"`
	Content    string    `json:"content" db:"content"`
	Images     string    `json:"images" db:"images"`
	LikeCount  int       `json:"like_count" db:"like_count"`
	CommentCount int     `json:"comment_count" db:"comment_count"`
	IsPublic   bool      `json:"is_public" db:"is_public"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
	// joined
	Nickname   string    `json:"nickname,omitempty" db:"nickname"`
	Avatar     string    `json:"avatar,omitempty" db:"avatar"`
	Liked      bool      `json:"liked,omitempty" db:"liked"`
}

type Comment struct {
	ID        int64     `json:"id" db:"id"`
	PostID    int64     `json:"post_id" db:"post_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ParentID  *int64    `json:"parent_id,omitempty" db:"parent_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Nickname  string    `json:"nickname,omitempty" db:"nickname"`
	Avatar    string    `json:"avatar,omitempty" db:"avatar"`
}

type Like struct {
	ID        int64     `json:"id" db:"id"`
	PostID    int64     `json:"post_id" db:"post_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type SubscribeMessage struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	PlantID   int64     `json:"plant_id" db:"plant_id"`
	TaskID    int64     `json:"task_id" db:"task_id"`
	TemplateID string   `json:"template_id" db:"template_id"`
	SentAt    *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
