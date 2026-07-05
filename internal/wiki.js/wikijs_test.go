package wikijs

import (
	"fmt"
	"testing"

	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load("../../.env")
}

func TestNewWikijsClient(t *testing.T) {
	client := NewWikijsClient()
	if client.GraphqlEndpoint == "" || client.Token == "" {
		t.Errorf("NewWikijsClient() should return a non-empty WikijsClient")
	}
}

func TestGetPages(t *testing.T) {
	client := NewWikijsClient()
	pages, err := client.GetPages()
	if err != nil {
		t.Errorf("GetPages() should not return an error")
	}
	if len(pages) == 0 {
		t.Errorf("GetPages() should return a non-empty list of pages")
	}
}

func TestGetTree(t *testing.T) {
	client := NewWikijsClient()
	tree, err := client.GetTree(0)
	if err != nil {
		t.Errorf("GetTree() should not return an error")
	}
	if len(tree) == 0 {
		t.Errorf("GetTree() should return a non-empty list of trees")
	}
}

func TestFetchPage(t *testing.T) {
	client := NewWikijsClient()
	page, err := client.FetchPage(5)
	if err != nil {
		t.Errorf("FetchPage() should not return an error")
	}
	if page == nil {
		t.Errorf("FetchPage() should return a non-empty PageDetail")
	}
}

func TestFetchPageByPath(t *testing.T) {
	client := NewWikijsClient()
	page, err := client.FetchPageByPath("456/456", "zh")
	if err != nil {
		t.Errorf("FetchPageByPath() should not return an error")
	}
	fmt.Println(*page)
	if page == nil {
		t.Errorf("FetchPageByPath() should return a non-empty PageDetail")
	}
}

func TestSearchPages(t *testing.T) {
	client := NewWikijsClient()
	pages, err := client.SearchPages("123")
	if err != nil {
		t.Errorf("SearchPages() should not return an error: %v", err)
	}
	if pages.TotalHits == 0 {
		t.Errorf("SearchPages() should return a non-empty list of pages")
	}
	if len(pages.Results) == 0 {
		t.Errorf("SearchPages() should return a non-empty list of pages")
	}
}
