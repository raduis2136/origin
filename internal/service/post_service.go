package service

import (
	"errors"
	"strings"

	"radius/internal/model"
	"radius/internal/repository"
)

const (
	defaultPostPage     = 1
	defaultPostPageSize = 10
	maxPostPageSize     = 100
)

var ErrPostNotFound = errors.New("post not found")

type PostService interface {
	Create(userID uint, title string, content string) (*model.Post, error)
	Get(userID uint, postID uint) (*model.Post, error)
	List(userID uint, page int, pageSize int) (*PostList, error)
	Update(userID uint, postID uint, title string, content string) (*model.Post, error)
	Delete(userID uint, postID uint) error
}

type PostList struct {
	Items    []model.Post `json:"items"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
	Total    int64        `json:"total"`
}

type postService struct {
	posts repository.PostRepository
}

func NewPostService(posts repository.PostRepository) PostService {
	return &postService{posts: posts}
}

func (s *postService) Create(userID uint, title string, content string) (*model.Post, error) {
	title, content, err := normalizePostInput(title, content)
	if err != nil {
		return nil, err
	}

	post := &model.Post{UserID: userID, Title: title, Content: content}
	if err := s.posts.Create(post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postService) Get(userID uint, postID uint) (*model.Post, error) {
	post, err := s.posts.FindByIDAndUserID(postID, userID)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, ErrPostNotFound
	}
	return post, nil
}

func (s *postService) List(userID uint, page int, pageSize int) (*PostList, error) {
	page, pageSize = normalizePagination(page, pageSize)
	offset := (page - 1) * pageSize
	items, total, err := s.posts.ListByUserID(userID, offset, pageSize)
	if err != nil {
		return nil, err
	}
	return &PostList{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *postService) Update(userID uint, postID uint, title string, content string) (*model.Post, error) {
	existing, err := s.Get(userID, postID)
	if err != nil {
		return nil, err
	}
	title, content, err = normalizePostInput(title, content)
	if err != nil {
		return nil, err
	}
	existing.Title = title
	existing.Content = content
	if err := s.posts.Update(existing); err != nil {
		return nil, err
	}
	return s.Get(userID, postID)
}

func (s *postService) Delete(userID uint, postID uint) error {
	deleted, err := s.posts.DeleteByIDAndUserID(postID, userID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrPostNotFound
	}
	return nil
}

func normalizePostInput(title string, content string) (string, string, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" {
		return "", "", errors.New("title is required")
	}
	if len([]rune(title)) > 200 {
		return "", "", errors.New("title must be less than or equal to 200 characters")
	}
	if content == "" {
		return "", "", errors.New("content is required")
	}
	return title, content, nil
}

func normalizePagination(page int, pageSize int) (int, int) {
	if page <= 0 {
		page = defaultPostPage
	}
	if pageSize <= 0 {
		pageSize = defaultPostPageSize
	}
	if pageSize > maxPostPageSize {
		pageSize = maxPostPageSize
	}
	return page, pageSize
}
