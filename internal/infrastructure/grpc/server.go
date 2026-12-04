package gapi

import (
	"context"
	"errors"
	"gcpfaqs-svc-faqs/internal/domain/persistence"
	"gcpfaqs-svc-faqs/internal/domain/services"
	"gcpfaqs-svc-faqs/internal/domain/types"
	"time"

	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

type Server struct {
	UnimplementedFaqServiceServer
	repository persistence.FaqRepository
}

func mapDomainError(err error, internalMsg string) error {
	switch {
	case errors.Is(err, types.ErrFaqAlreadyExists):
		return status.Errorf(codes.AlreadyExists, "Faq already exists: %v", err)
	case errors.Is(err, types.ErrFaqNotFound):
		return status.Errorf(codes.NotFound, "Faq not found: %v", err)
	case errors.Is(err, types.ErrInvalidStatus):
		return status.Errorf(codes.InvalidArgument, "invalid status: %v", err)
	case errors.Is(err, types.ErrInvalidTitle):
		return status.Errorf(codes.InvalidArgument, "invalid title: %v", err)
	case errors.Is(err, types.ErrInvalidContent):
		return status.Errorf(codes.InvalidArgument, "invalid content: %v", err)
	case errors.Is(err, types.ErrInvalidTags):
		return status.Errorf(codes.InvalidArgument, "invalid tags: %v", err)
	case errors.Is(err, types.ErrInvalidPoster):
		return status.Errorf(codes.InvalidArgument, "invalid poster: %v", err)
	case errors.Is(err, types.ErrInvalidVideoURL):
		return status.Errorf(codes.InvalidArgument, "invalid video URL: %v", err)
	case errors.Is(err, types.ErrInvalidVideoPlaylistID):
		return status.Errorf(codes.InvalidArgument, "invalid video playlist ID: %v", err)
	case errors.Is(err, types.ErrInvalidYoutubeID):
		return status.Errorf(codes.InvalidArgument, "invalid YouTube ID: %v", err)
	default:
		return status.Errorf(codes.Internal, "%s: %v", internalMsg, err)
	}
}
func NewServer(repository persistence.FaqRepository) *Server {
	return &Server{
		repository: repository,
	}
}

func (s *Server) CreateFaq(ctx context.Context, req *CreateFaqRequest) (*CreateFaqResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Title == "" {
		return nil, types.ErrInvalidTitle
	}
	if req.Content == "" {
		return nil, types.ErrInvalidContent
	}
	if len(req.Tags) == 0 {
		return nil, types.ErrInvalidTags
	}
	if req.Poster == "" {
		return nil, types.ErrInvalidPoster
	}
	if req.VideoURL == "" {
		return nil, types.ErrInvalidVideoURL
	}
	if req.VideoPlaylistID == "" {
		return nil, types.ErrInvalidVideoPlaylistID
	}
	if req.YoutubeID == "" {
		return nil, types.ErrInvalidYoutubeID
	}

	service := services.NewSaveFaqUseCase(s.repository)
	id, err := service.Do(req.Title, req.Content, req.Poster, req.Tags, req.VideoURL, req.VideoPlaylistID, req.YoutubeID)
	if err != nil {
		return nil, mapDomainError(err, "failed to create Faq")
	}

	return &CreateFaqResponse{
		Id: id,
	}, nil
}

func (s *Server) GetFaq(ctx context.Context, req *GetFaqRequest) (*GetFaqResponse, error) {
	if req == nil || req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	service := services.NewGetFaqUseCase(s.repository)
	Faq, err := service.Do(req.Id)
	if err != nil {
		return nil, mapDomainError(err, "failed to get Faq")
	}

	return &GetFaqResponse{
		Id:              Faq.ID.Value(),
		Title:           Faq.Title.Value(),
		Content:         Faq.Content.Value(),
		Tags:            Faq.Tags.Value(),
		Poster:          Faq.Poster.Value(),
		VideoURL:        Faq.VideoURL.Value(),
		VideoPlaylistID: Faq.VideoPlaylistID.Value(),
		YoutubeID:       Faq.YoutubeID.Value(),
		CreatedAt:       Faq.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       Faq.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Server) UpdateFaq(ctx context.Context, req *UpdateFaqRequest) (*UpdateFaqResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Id == "" {
		return nil, types.ErrInvalidID
	}
	if req.Title == "" {
		return nil, types.ErrInvalidTitle
	}
	if req.Content == "" {
		return nil, types.ErrInvalidContent
	}
	if len(req.Tags) == 0 {
		return nil, types.ErrInvalidTags
	}
	if req.Poster == "" {
		return nil, types.ErrInvalidPoster
	}
	if req.VideoURL == "" {
		return nil, types.ErrInvalidVideoURL
	}
	if req.VideoPlaylistID == "" {
		return nil, types.ErrInvalidVideoPlaylistID
	}
	if req.YoutubeID == "" {
		return nil, types.ErrInvalidYoutubeID
	}

	service := services.NewUpdateFaqUseCase(s.repository)
	err := service.Do(req.Id, req.Title, req.Content, req.Poster, req.Tags, req.VideoURL, req.VideoPlaylistID, req.YoutubeID)
	if err != nil {
		return nil, mapDomainError(err, "failed to update Faq")
	}

	return &UpdateFaqResponse{
		Updated: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Server) DeleteFaq(ctx context.Context, req *DeleteFaqRequest) (*DeleteFaqResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Id == "" {
		return nil, types.ErrInvalidID
	}

	service := services.NewDeleteFaqUseCase(s.repository)
	err := service.Do(req.Id)
	if err != nil {
		return nil, mapDomainError(err, "failed to delete Faq")
	}

	return &DeleteFaqResponse{
		Deleted: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Server) ListFaqs(ctx context.Context, req *ListFaqsRequest) (*ListFaqsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	service := services.NewListFaqUseCase(s.repository)
	Faqs, err := service.Do()
	if err != nil {
		return nil, mapDomainError(err, "failed to list Faqs")
	}

	items := make([]*Faq, 0, len(Faqs))
	for _, t := range Faqs {
		items = append(items, &Faq{
			Id:        t.ID.Value(),
			Title:     t.Title.Value(),
			Content:   t.Content.Value(),
			Tags:      t.Tags.Value(),
			Poster:    t.Poster.Value(),
			CreatedAt: t.CreatedAt.Format(time.RFC3339),
			UpdatedAt: t.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &ListFaqsResponse{
		Faqs: items,
	}, nil
}
