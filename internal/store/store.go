package store

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Article struct {
	ID        string
	Title     string
	Body      string
	Author    string
	Status    string
	Tags      []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Store struct {
	db *sql.DB
}

func New(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Migrate(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}
	_, err = s.db.Exec(string(data))
	return err
}

func (s *Store) GetArticles(status *string) ([]Article, error) {
	query := `SELECT id, title, body, author, status, created_at, updated_at FROM articles`
	args := []any{}
	if status != nil {
		query += ` WHERE status = $1`
		args = append(args, *status)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Body, &a.Author, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.Tags, err = s.getTags(a.ID)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (s *Store) GetArticle(id string) (*Article, error) {
	a := &Article{}
	err := s.db.QueryRow(
		`SELECT id, title, body, author, status, created_at, updated_at FROM articles WHERE id = $1`, id,
	).Scan(&a.ID, &a.Title, &a.Body, &a.Author, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.Tags, err = s.getTags(a.ID)
	return a, err
}

func (s *Store) CreateArticle(title, body, author string, tags []string) (*Article, error) {
	a := &Article{}
	err := s.db.QueryRow(
		`INSERT INTO articles (title, body, author) VALUES ($1, $2, $3)
		 RETURNING id, title, body, author, status, created_at, updated_at`,
		title, body, author,
	).Scan(&a.ID, &a.Title, &a.Body, &a.Author, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := s.setTags(a.ID, tags); err != nil {
		return nil, err
	}
	a.Tags = tags
	return a, nil
}

func (s *Store) UpdateArticle(id string, title, body *string, tags *[]string) (*Article, error) {
	setParts := []string{"updated_at = NOW()"}
	args := []any{}
	i := 1

	if title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", i))
		args = append(args, *title)
		i++
	}
	if body != nil {
		setParts = append(setParts, fmt.Sprintf("body = $%d", i))
		args = append(args, *body)
		i++
	}

	args = append(args, id)
	query := fmt.Sprintf(
		`UPDATE articles SET %s WHERE id = $%d
		 RETURNING id, title, body, author, status, created_at, updated_at`,
		strings.Join(setParts, ", "), i,
	)

	a := &Article{}
	err := s.db.QueryRow(query, args...).Scan(
		&a.ID, &a.Title, &a.Body, &a.Author, &a.Status, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("article not found")
	}
	if err != nil {
		return nil, err
	}

	if tags != nil {
		if err := s.setTags(a.ID, *tags); err != nil {
			return nil, err
		}
		a.Tags = *tags
	} else {
		a.Tags, err = s.getTags(a.ID)
		if err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (s *Store) PublishArticle(id string) (*Article, error) {
	a := &Article{}
	err := s.db.QueryRow(
		`UPDATE articles SET status = 'PUBLISHED', updated_at = NOW() WHERE id = $1
		 RETURNING id, title, body, author, status, created_at, updated_at`, id,
	).Scan(&a.ID, &a.Title, &a.Body, &a.Author, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("article not found")
	}
	if err != nil {
		return nil, err
	}
	a.Tags, err = s.getTags(a.ID)
	return a, err
}

func (s *Store) DeleteArticle(id string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM articles WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) getTags(articleID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT tag FROM article_tags WHERE article_id = $1 ORDER BY tag`, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	if tags == nil {
		tags = []string{}
	}
	return tags, rows.Err()
}

func (s *Store) setTags(articleID string, tags []string) error {
	_, err := s.db.Exec(`DELETE FROM article_tags WHERE article_id = $1`, articleID)
	if err != nil {
		return err
	}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		_, err = s.db.Exec(`INSERT INTO article_tags (article_id, tag) VALUES ($1, $2)`, articleID, tag)
		if err != nil {
			return err
		}
	}
	return nil
}
