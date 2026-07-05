package wikijs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type GraphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type GraphqlResponse[T any] struct {
	Data   T              `json:"data"`
	Errors []GraphqlError `json:"errors"`
}

type GraphqlError struct {
	Message string `json:"message"`
}

type WikijsClient struct {
	GraphqlEndpoint string
	Token           string
	Mutex           sync.Mutex
}

func NewWikijsClient() *WikijsClient {
	return &WikijsClient{
		GraphqlEndpoint: os.Getenv("GRAPHQL_ENDPOINT"),
		Token:           os.Getenv("TOKEN"),
		Mutex:           sync.Mutex{},
	}
}

type PageResponse struct {
	Pages struct {
		List []Page `json:"list"`
	} `json:"pages"`
}

type Page struct {
	ID          int64     `json:"id"`
	Locale      string    `json:"locale"`
	Path        string    `json:"path"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (c *WikijsClient) executeQuery(query string, vars map[string]any, target any) error {
	reqBody := GraphqlRequest{
		Query:     query,
		Variables: vars,
	}
	buf, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.GraphqlEndpoint, bytes.NewBuffer(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(respBodyBytes))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBodyBytes))
	}

	var graphqlResp GraphqlResponse[json.RawMessage]
	if err := json.Unmarshal(respBodyBytes, &graphqlResp); err != nil {
		return err
	}
	if len(graphqlResp.Errors) > 0 {
		return fmt.Errorf("graphql errors: %v", graphqlResp.Errors)
	}

	dataBytes, err := json.Marshal(graphqlResp.Data)
	if err != nil {
		return err
	}
	fmt.Printf("graphql response: %s\n", string(dataBytes))
	return json.Unmarshal(dataBytes, target)
}

func (c *WikijsClient) GetPages() ([]Page, error) {
	query := `
{
  pages {
    list (orderBy: ID) {
		id
		locale
		path
		title
		description
		createdAt
		updatedAt
    }
  }
}
`
	var resp PageResponse
	if err := c.executeQuery(query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Pages.List, nil
}

type Tree struct {
	ID       int64  `json:"id"`
	Locale   string `json:"locale"`
	Path     string `json:"path"`
	Title    string `json:"title"`
	IsFolder bool   `json:"isFolder"`
	Depth    int    `json:"depth"`
	PageID   int64  `json:"pageId"`
}

type TreeResponse struct {
	Pages struct {
		Tree []Tree `json:"tree"`
	} `json:"pages"`
}

func (c *WikijsClient) GetTree(parentID int64) ([]Tree, error) {
	query := `
query ($parentID: Int!) {
  pages {
    tree (parent: $parentID, mode: ALL, locale: "", includeAncestors: true) {
		id
		locale
		path
		title
		isFolder
		depth
		pageId
    }
  }
}
`
	var resp TreeResponse
	if err := c.executeQuery(query, map[string]any{"parentID": parentID}, &resp); err != nil {
		return nil, err
	}
	return resp.Pages.Tree, nil
}

type SearchResultItem struct {
	ID          string `json:"id"`
	Locale      string `json:"locale"`
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type SearchResult struct {
	Suggestions []any              `json:"suggestions"`
	TotalHits   int                `json:"totalHits"`
	Results     []SearchResultItem `json:"results"`
}

type SearchResponse struct {
	Pages struct {
		Search *SearchResult `json:"search"`
	} `json:"pages"`
}

func (c *WikijsClient) SearchPages(keyword string) (*SearchResult, error) {
	query := `
query ($query: String!) {
  pages {
    search(query: $query) {
      suggestions
      totalHits
      results {
        id
        title
        description
        path
        locale
      }
    }
  }
}
`
	var resp SearchResponse
	if err := c.executeQuery(query, map[string]any{"query": keyword}, &resp); err != nil {
		return nil, err
	}
	return resp.Pages.Search, nil
}

type Tag struct {
	ID        int64     `json:"id"`
	Tag       string    `json:"tag"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type PageDetail struct {
	ID           int64     `json:"id"`
	Path         string    `json:"path"`
	Hash         string    `json:"hash"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Tags         []Tag     `json:"tags"`
	Content      string    `json:"content"`
	Render       string    `json:"render"`
	ContentType  string    `json:"contentType"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Editor       string    `json:"editor"`
	Locale       string    `json:"locale"`
	AuthorName   string    `json:"authorName"`
	AuthorEmail  string    `json:"authorEmail"`
	CreatorName  string    `json:"creatorName"`
	CreatorEmail string    `json:"creatorEmail"`
}

type PageDetailResponse struct {
	Pages struct {
		Single PageDetail `json:"single"`
	} `json:"pages"`
}

func (c *WikijsClient) FetchPage(id int64) (*PageDetail, error) {
	query := `
query ($id: Int!) {
  pages {
    single(id: $id) {
      id
      path
      hash
      title
      description
      tags {
        id
        tag
        title
        createdAt
        updatedAt
      }
      content
      render
      contentType
      createdAt
      updatedAt
      editor
      locale
      authorName
      authorEmail
      creatorName
      creatorEmail
    }
  }
}
`
	var resp PageDetailResponse
	if err := c.executeQuery(query, map[string]any{"id": id}, &resp); err != nil {
		return nil, err
	}
	return &resp.Pages.Single, nil
}

type PageDetailByPathResponse struct {
	Pages struct {
		Single PageDetail `json:"singleByPath"`
	} `json:"pages"`
}

func (c *WikijsClient) FetchPageByPath(path string, locale string) (*PageDetail, error) {
	query := `
query ($path: String!, $locale: String!) {
  pages {
    singleByPath(path: $path, locale:$locale) {
      id
      path
      hash
      title
      description
      tags {
        id
        tag
        title
        createdAt
        updatedAt
      }
      content
      render
      contentType
      createdAt
      updatedAt
      editor
      locale
      authorName
      authorEmail
      creatorName
      creatorEmail
    }
  }
}`
	var resp PageDetailByPathResponse
	if err := c.executeQuery(query, map[string]any{"path": path, "locale": locale}, &resp); err != nil {
		return nil, err
	}
	return &resp.Pages.Single, nil
}

type CreatePage struct {
	Content          string    `json:"content"`
	Description      string    `json:"description"`
	Editor           string    `json:"editor"`
	IsPrivate        bool      `json:"isPrivate"`
	IsPublished      bool      `json:"isPublished"`
	Locale           string    `json:"locale"`
	Path             string    `json:"path"`
	PublishEndDate   time.Time `json:"publishEndDate"`
	PublishStartDate time.Time `json:"publishStartDate"`
	ScriptCss        string    `json:"scriptCss"`
	ScriptJs         string    `json:"scriptJs"`
	Tags             []string  `json:"tags"`
	Title            string    `json:"title"`
}

type CreatePageResult struct {
	Succeeded bool   `json:"succeeded"`
	ErrorCode int    `json:"errorCode"`
	Slug      string `json:"slug"`
	Message   string `json:"message"`
}

type CreatePageResponse struct {
	Pages struct {
		Create struct {
			ResponseResult CreatePageResult `json:"responseResult"`
			Page           struct {
				ID        int64     `json:"id"`
				UpdatedAt time.Time `json:"updatedAt"`
			} `json:"page"`
		} `json:"create"`
	} `json:"pages"`
}

func (c *WikijsClient) CreatePage(page *CreatePage) (*CreatePageResult, error) {
	query := `
mutation ($content: String!, $description: String!, $editor: String!, $isPrivate: Boolean!, $isPublished: Boolean!, $locale: String!, $path: String!, $publishEndDate: Date, $publishStartDate: Date, $scriptCss: String, $scriptJs: String, $tags: [String]!, $title: String!) {
  pages {
    create(content: $content, description: $description, editor: $editor, isPrivate: $isPrivate, isPublished: $isPublished, locale: $locale, path: $path, publishEndDate: $publishEndDate, publishStartDate: $publishStartDate, scriptCss: $scriptCss, scriptJs: $scriptJs, tags: $tags, title: $title) {
      responseResult {
        succeeded
        errorCode
        slug
        message
        __typename
      }
      page {
        id
        updatedAt
        __typename
      }
      __typename
    }
    __typename
  }
}
`
	var resp CreatePageResponse
	if err := c.executeQuery(query, map[string]any{
		"content":          page.Content,
		"description":      page.Description,
		"editor":           page.Editor,
		"isPrivate":        page.IsPrivate,
		"isPublished":      page.IsPublished,
		"locale":           page.Locale,
		"path":             page.Path,
		"publishEndDate":   page.PublishEndDate,
		"publishStartDate": page.PublishStartDate,
		"scriptCss":        page.ScriptCss,
		"scriptJs":         page.ScriptJs,
		"tags":             page.Tags,
		"title":            page.Title},
		&resp); err != nil {
		return nil, err
	}
	return &resp.Pages.Create.ResponseResult, nil
}
