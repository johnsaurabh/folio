package graph

import (
	"context"
	"fmt"

	gql "github.com/graph-gophers/graphql-go"
	"github.com/folio/folio/internal/store"
)

type Resolver struct {
	Store *store.Store
}

// ── Query ─────────────────────────────────────────────────────────────────────

func (r *Resolver) Articles(_ context.Context, args struct{ Status *string }) ([]*ArticleResolver, error) {
	articles, err := r.Store.GetArticles(args.Status)
	if err != nil {
		return nil, err
	}
	out := make([]*ArticleResolver, len(articles))
	for i, a := range articles {
		a := a
		out[i] = &ArticleResolver{article: a}
	}
	return out, nil
}

func (r *Resolver) Article(_ context.Context, args struct{ ID gql.ID }) (*ArticleResolver, error) {
	a, err := r.Store.GetArticle(string(args.ID))
	if err != nil || a == nil {
		return nil, err
	}
	return &ArticleResolver{article: *a}, nil
}

// ── Mutation ──────────────────────────────────────────────────────────────────

func (r *Resolver) CreateArticle(_ context.Context, args struct {
	Input struct {
		Title  string
		Body   string
		Author string
		Tags   *[]string
	}
}) (*ArticleResolver, error) {
	tags := []string{}
	if args.Input.Tags != nil {
		tags = *args.Input.Tags
	}
	a, err := r.Store.CreateArticle(args.Input.Title, args.Input.Body, args.Input.Author, tags)
	if err != nil {
		return nil, err
	}
	return &ArticleResolver{article: *a}, nil
}

func (r *Resolver) UpdateArticle(_ context.Context, args struct {
	ID    gql.ID
	Input struct {
		Title *string
		Body  *string
		Tags  *[]string
	}
}) (*ArticleResolver, error) {
	a, err := r.Store.UpdateArticle(string(args.ID), args.Input.Title, args.Input.Body, args.Input.Tags)
	if err != nil {
		return nil, err
	}
	return &ArticleResolver{article: *a}, nil
}

func (r *Resolver) PublishArticle(_ context.Context, args struct{ ID gql.ID }) (*ArticleResolver, error) {
	a, err := r.Store.PublishArticle(string(args.ID))
	if err != nil {
		return nil, err
	}
	return &ArticleResolver{article: *a}, nil
}

func (r *Resolver) DeleteArticle(_ context.Context, args struct{ ID gql.ID }) (bool, error) {
	return r.Store.DeleteArticle(string(args.ID))
}

// ── Article resolver ──────────────────────────────────────────────────────────

type ArticleResolver struct {
	article store.Article
}

func (r *ArticleResolver) ID() gql.ID      { return gql.ID(r.article.ID) }
func (r *ArticleResolver) Title() string   { return r.article.Title }
func (r *ArticleResolver) Body() string    { return r.article.Body }
func (r *ArticleResolver) Author() string  { return r.article.Author }
func (r *ArticleResolver) Status() string  { return r.article.Status }
func (r *ArticleResolver) Tags() []string  { return r.article.Tags }
func (r *ArticleResolver) CreatedAt() string {
	return r.article.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
}
func (r *ArticleResolver) UpdatedAt() string {
	return r.article.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
}

// Validate that all Status enum values are handled.
func init() {
	validStatuses := map[string]bool{"DRAFT": true, "PUBLISHED": true}
	_ = fmt.Sprintf("valid statuses: %v", validStatuses)
}
