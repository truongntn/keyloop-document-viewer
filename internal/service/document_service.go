package service

import (
	"context"
	"log/slog"
	"sort"
	"sync"

	"github.com/truongntn/keyloop-document-viewer/internal/client"
	"github.com/truongntn/keyloop-document-viewer/internal/domain"
)

// DocumentRepository persists search audit metadata.
type DocumentRepository interface {
	SaveSearch(ctx context.Context, record domain.SearchRecord) error
}

// Service aggregates documents from Sales and Service systems.
type Service struct {
	Sales   client.DocumentClient
	Service client.DocumentClient
	Repo    DocumentRepository
	Logger  *slog.Logger
}

// GetDocuments fetches Sales and Service documents in parallel and merges them.
//
// Partial failure policy: if one source fails, documents from the other source
// are still returned and each source has an explicit status in the response.
func (s *Service) GetDocuments(ctx context.Context, vin string) domain.AggregatedDocuments {
	vin = domain.NormalizeVIN(vin)
	result := domain.AggregatedDocuments{
		VIN:       vin,
		Documents: []domain.Document{},
		Sources:   map[string]domain.SourceStatus{},
	}

	var (
		wg          sync.WaitGroup
		salesDocs   []domain.Document
		serviceDocs []domain.Document
		salesErr    error
		serviceErr  error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		salesDocs, salesErr = s.Sales.GetDocuments(ctx, vin)
	}()
	go func() {
		defer wg.Done()
		serviceDocs, serviceErr = s.Service.GetDocuments(ctx, vin)
	}()
	wg.Wait()

	if salesErr == nil {
		result.Documents = append(result.Documents, salesDocs...)
		result.Sources["sales"] = domain.SourceStatus{Status: "success"}
	} else {
		result.Sources["sales"] = domain.SourceStatus{Status: "error", Error: salesErr.Error()}
		s.logger().Warn("sales source failed", "vin", vin, "error", salesErr)
	}

	if serviceErr == nil {
		result.Documents = append(result.Documents, serviceDocs...)
		result.Sources["service"] = domain.SourceStatus{Status: "success"}
	} else {
		result.Sources["service"] = domain.SourceStatus{Status: "error", Error: serviceErr.Error()}
		s.logger().Warn("service source failed", "vin", vin, "error", serviceErr)
	}

	sort.SliceStable(result.Documents, func(i, j int) bool {
		return result.Documents[i].CreatedAt.Before(result.Documents[j].CreatedAt)
	})

	if s.Repo != nil {
		record := domain.SearchRecord{
			VIN:           vin,
			DocumentCount: len(result.Documents),
			SalesStatus:   result.Sources["sales"].Status,
			ServiceStatus: result.Sources["service"].Status,
		}
		if err := s.Repo.SaveSearch(ctx, record); err != nil {
			s.logger().Error("failed to persist search history", "vin", vin, "error", err)
		}
	}

	return result
}

func (s *Service) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}
