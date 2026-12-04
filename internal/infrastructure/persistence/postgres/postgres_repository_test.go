package postgres

import (
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"gcpfaqs-svc-faqs/internal/domain/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPostgresFaqRepositoryCRUD(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	println("POSTGRES_TEST_DSN:", dsn)
	if dsn == "" {
		log.Fatal("set POSTGRES_TEST_DSN to run the PostgreSQL integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get underlying database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close database connection: %v", err)
		}
	})
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	repository := NewPostgresFaqRepository(db)
	createdAt, updatedAt := time.Now(), time.Now()
	faq, err := models.NewFaq(
		"PostgreSQL repository test",
		"Test content for PostgreSQL repository CRUD",
		"https://example.com/poster.jpg",
		[]string{"integration", "postgres"},
		"https://example.com/video",
		"123e4567-e89b-42d3-a456-426614174000",
		"test-youtube-id",
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		t.Fatalf("create test FAQ: %v", err)
	}

	saved := false
	t.Cleanup(func() {
		if saved {
			if err := db.Where("id = ?", faq.ID.Value()).Delete(&faqRecord{}).Error; err != nil {
				t.Errorf("clean up test FAQ: %v", err)
			}
		}
	})

	if err := repository.Save(faq); err != nil {
		t.Fatalf("save FAQ: %v", err)
	}
	saved = true

	got, err := repository.Get(faq.ID)
	if err != nil {
		t.Fatalf("get saved FAQ: %v", err)
	}
	if got.ID.Value() != faq.ID.Value() ||
		got.Title.Value() != faq.Title.Value() ||
		got.Content.Value() != faq.Content.Value() ||
		got.Poster.Value() != faq.Poster.Value() ||
		got.VideoURL.Value() != faq.VideoURL.Value() ||
		got.VideoPlaylistID.Value() != faq.VideoPlaylistID.Value() ||
		got.YoutubeID.Value() != faq.YoutubeID.Value() ||
		len(got.Tags.Value()) != len(faq.Tags.Value()) ||
		got.Tags.Value()[0] != faq.Tags.Value()[0] ||
		got.Tags.Value()[1] != faq.Tags.Value()[1] {
		t.Fatalf("loaded FAQ does not match saved value: got %+v, want %+v", got, faq)
	}

	createdAt, updatedAt = time.Now(), time.Now()
	updated, err := models.NewFaq(
		"Updated PostgreSQL repository test",
		"Updated test content for PostgreSQL repository CRUD",
		"https://example.com/updated-poster.jpg",
		[]string{"updated", "postgres"},
		"https://example.com/updated-video",
		"123e4567-e89b-42d3-a456-426614174001",
		"updated-youtube-id",
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		t.Fatalf("create updated test FAQ: %v", err)
	}
	updated.ID = faq.ID

	if err := repository.Update(updated); err != nil {
		t.Fatalf("update FAQ: %v", err)
	}

	got, err = repository.Get(updated.ID)
	if err != nil {
		t.Fatalf("get updated FAQ: %v", err)
	}
	if got.Title.Value() != updated.Title.Value() ||
		got.Content.Value() != updated.Content.Value() ||
		got.Poster.Value() != updated.Poster.Value() ||
		got.VideoURL.Value() != updated.VideoURL.Value() ||
		got.VideoPlaylistID.Value() != updated.VideoPlaylistID.Value() ||
		got.YoutubeID.Value() != updated.YoutubeID.Value() ||
		len(got.Tags.Value()) != len(updated.Tags.Value()) ||
		got.Tags.Value()[0] != updated.Tags.Value()[0] ||
		got.Tags.Value()[1] != updated.Tags.Value()[1] {
		t.Fatalf("loaded FAQ was not updated: got %+v, want %+v", got, updated)
	}

	faqs, err := repository.List()
	if err != nil {
		t.Fatalf("list FAQs: %v", err)
	}
	found := false
	for _, item := range faqs {
		if item.ID.Value() == updated.ID.Value() {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("list did not include FAQ %q", updated.ID.Value())
	}

	if err := repository.Delete(updated.ID); err != nil {
		t.Fatalf("delete FAQ: %v", err)
	}
	saved = false

	if _, err := repository.Get(updated.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted FAQ error = %v, want %v", err, gorm.ErrRecordNotFound)
	}
}
