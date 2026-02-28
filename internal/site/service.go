package site

import (
	"context"
	"errors"

	"github.com/ariefsn/cadel/pkg/models"
	"github.com/google/uuid"
)

type siteService struct {
	repo models.SiteRepository
}

func NewSiteService(repo models.SiteRepository) models.SiteService {
	return &siteService{repo: repo}
}

func (s *siteService) GetSite(ctx context.Context, id string) (*models.Site, error) {
	return s.repo.GetSite(ctx, id)
}

func (s *siteService) ListSites(ctx context.Context) ([]*models.Site, error) {
	return s.repo.ListSites(ctx)
}

func (s *siteService) CreateSite(ctx context.Context, input models.CreateSiteInput) (*models.Site, error) {
	site := &models.Site{
		ID:         uuid.New().String(),
		Type:       input.Type,
		Upstream:   input.Upstream,
		StaticPath: input.StaticPath,
		Enabled:    true,
	}
	if input.Enabled != nil {
		site.Enabled = *input.Enabled
	}
	created, err := s.repo.CreateSite(ctx, site)
	if err != nil {
		return nil, err
	}
	for _, di := range input.Domains {
		isPrimary := di.IsPrimary != nil && *di.IsPrimary
		domain := &models.SiteDomain{
			ID:        uuid.New().String(),
			SiteID:    created.ID,
			Domain:    di.Domain,
			IsPrimary: isPrimary,
		}
		d, err := s.repo.CreateSiteDomain(ctx, domain)
		if err != nil {
			return nil, err
		}
		created.Domains = append(created.Domains, *d)
	}
	if input.SSL != nil {
		ssl := &models.SiteSSL{
			SiteID:         created.ID,
			Provider:       input.SSL.Provider,
			CustomCertPath: input.SSL.CustomCertPath,
			CustomKeyPath:  input.SSL.CustomKeyPath,
			Email:          input.SSL.Email,
		}
		createdSSL, err := s.repo.CreateSiteSSL(ctx, ssl)
		if err != nil {
			return nil, err
		}
		created.SSL = createdSSL
	}
	return created, nil
}

func (s *siteService) UpdateSite(ctx context.Context, id string, input models.UpdateSiteInput) (*models.Site, error) {
	site, err := s.repo.GetSite(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Type != nil {
		site.Type = *input.Type
	}
	if input.Upstream != nil {
		site.Upstream = input.Upstream
	}
	if input.StaticPath != nil {
		site.StaticPath = input.StaticPath
	}
	if input.Enabled != nil {
		site.Enabled = *input.Enabled
	}
	if err := s.repo.UpdateSite(ctx, site); err != nil {
		return nil, err
	}
	return site, nil
}

func (s *siteService) DeleteSite(ctx context.Context, id string) error {
	if _, err := s.repo.GetSite(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteSite(ctx, id)
}

func (s *siteService) AddSiteDomain(ctx context.Context, siteID string, input models.SiteDomainInput) (*models.SiteDomain, error) {
	if _, err := s.repo.GetSite(ctx, siteID); err != nil {
		return nil, errors.New("site not found")
	}
	isPrimary := input.IsPrimary != nil && *input.IsPrimary
	domain := &models.SiteDomain{
		ID:        uuid.New().String(),
		SiteID:    siteID,
		Domain:    input.Domain,
		IsPrimary: isPrimary,
	}
	return s.repo.CreateSiteDomain(ctx, domain)
}

func (s *siteService) RemoveSiteDomain(ctx context.Context, id string) error {
	if _, err := s.repo.GetSiteDomain(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteSiteDomain(ctx, id)
}

func (s *siteService) SetPrimaryDomain(ctx context.Context, id, siteID string) error {
	if _, err := s.repo.GetSiteDomain(ctx, id); err != nil {
		return err
	}
	return s.repo.SetPrimaryDomain(ctx, id, siteID)
}

func (s *siteService) UpsertSiteSSL(ctx context.Context, siteID string, input models.SiteSSLInput) (*models.SiteSSL, error) {
	ssl := &models.SiteSSL{
		SiteID:         siteID,
		Provider:       input.Provider,
		CustomCertPath: input.CustomCertPath,
		CustomKeyPath:  input.CustomKeyPath,
		Email:          input.Email,
	}
	existing, err := s.repo.GetSiteSSL(ctx, siteID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return s.repo.CreateSiteSSL(ctx, ssl)
	}
	if err := s.repo.UpdateSiteSSL(ctx, ssl); err != nil {
		return nil, err
	}
	return ssl, nil
}
