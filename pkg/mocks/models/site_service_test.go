package models

import (
	"context"
	"errors"
	"testing"

	sitepkg "github.com/ariefsn/cadel/internal/site"
	"github.com/ariefsn/cadel/pkg/helper"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// GetSite tests

func TestSiteService_GetSite_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	expected := &models.Site{
		ID:      siteID,
		Type:    models.SiteTypeReverseProxy,
		Enabled: true,
		Domains: []models.SiteDomain{},
	}

	repo.EXPECT().GetSite(mock.Anything, siteID).Return(expected, nil).Once()

	result, err := svc.GetSite(ctx, siteID)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestSiteService_GetSite_NotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSite(mock.Anything, "nonexistent").Return(nil, errors.New("site not found")).Once()

	result, err := svc.GetSite(ctx, "nonexistent")

	assert.Error(t, err)
	assert.Nil(t, result)
}

// ListSites tests

func TestSiteService_ListSites_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	expected := []*models.Site{
		{ID: "site-1", Type: models.SiteTypeReverseProxy, Enabled: true, Domains: []models.SiteDomain{}},
		{ID: "site-2", Type: models.SiteTypeStaticFile, Enabled: false, Domains: []models.SiteDomain{}},
	}

	repo.EXPECT().ListSites(mock.Anything).Return(expected, nil).Once()

	result, err := svc.ListSites(ctx)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestSiteService_ListSites_Empty(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().ListSites(mock.Anything).Return([]*models.Site{}, nil).Once()

	result, err := svc.ListSites(ctx)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

// CreateSite tests

func TestSiteService_CreateSite_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	upstream := "http://localhost:3000"
	input := models.CreateSiteInput{
		Type:     models.SiteTypeReverseProxy,
		Upstream: &upstream,
		Domains: []models.SiteDomainInput{
			{Domain: "example.com", IsPrimary: helper.ToPtr(true)},
		},
	}

	createdSite := &models.Site{
		ID:       "site-new",
		Type:     input.Type,
		Upstream: &upstream,
		Enabled:  true,
		Domains:  []models.SiteDomain{},
	}
	createdDomain := &models.SiteDomain{
		ID:        "domain-1",
		SiteID:    createdSite.ID,
		Domain:    "example.com",
		IsPrimary: true,
	}

	repo.EXPECT().CreateSite(mock.Anything, mock.MatchedBy(func(s *models.Site) bool {
		return s.Type == input.Type && s.Enabled
	})).Return(createdSite, nil).Once()
	repo.EXPECT().CreateSiteDomain(mock.Anything, mock.MatchedBy(func(d *models.SiteDomain) bool {
		return d.Domain == "example.com" && d.IsPrimary && d.SiteID == createdSite.ID
	})).Return(createdDomain, nil).Once()

	result, err := svc.CreateSite(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "site-new", result.ID)
	assert.Len(t, result.Domains, 1)
	assert.Equal(t, "example.com", result.Domains[0].Domain)
}

func TestSiteService_CreateSite_WithSSL(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	upstream := "http://localhost:8080"
	email := "admin@example.com"
	input := models.CreateSiteInput{
		Type:     models.SiteTypeReverseProxy,
		Upstream: &upstream,
		Domains: []models.SiteDomainInput{
			{Domain: "secure.example.com"},
		},
		SSL: &models.SiteSSLInput{
			Provider: models.SSLProviderLetsEncrypt,
			Email:    &email,
		},
	}

	createdSite := &models.Site{
		ID:      "site-ssl",
		Type:    input.Type,
		Enabled: true,
		Domains: []models.SiteDomain{},
	}
	createdDomain := &models.SiteDomain{
		ID:     "domain-ssl",
		SiteID: createdSite.ID,
		Domain: "secure.example.com",
	}
	createdSSL := &models.SiteSSL{
		SiteID:   createdSite.ID,
		Provider: models.SSLProviderLetsEncrypt,
		Email:    &email,
	}

	repo.EXPECT().CreateSite(mock.Anything, mock.Anything).Return(createdSite, nil).Once()
	repo.EXPECT().CreateSiteDomain(mock.Anything, mock.Anything).Return(createdDomain, nil).Once()
	repo.EXPECT().CreateSiteSSL(mock.Anything, mock.MatchedBy(func(s *models.SiteSSL) bool {
		return s.SiteID == createdSite.ID && s.Provider == models.SSLProviderLetsEncrypt
	})).Return(createdSSL, nil).Once()

	result, err := svc.CreateSite(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotNil(t, result.SSL)
	assert.Equal(t, models.SSLProviderLetsEncrypt, result.SSL.Provider)
}

func TestSiteService_CreateSite_DefaultEnabled(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	// Enabled is nil in input, so it should default to true
	enabled := false
	input := models.CreateSiteInput{
		Type:    models.SiteTypeStaticFile,
		Enabled: &enabled,
		Domains: []models.SiteDomainInput{
			{Domain: "static.example.com"},
		},
	}

	createdSite := &models.Site{
		ID:      "site-static",
		Type:    input.Type,
		Enabled: false,
		Domains: []models.SiteDomain{},
	}
	createdDomain := &models.SiteDomain{
		ID:     "domain-static",
		SiteID: createdSite.ID,
		Domain: "static.example.com",
	}

	repo.EXPECT().CreateSite(mock.Anything, mock.MatchedBy(func(s *models.Site) bool {
		return !s.Enabled // explicitly disabled
	})).Return(createdSite, nil).Once()
	repo.EXPECT().CreateSiteDomain(mock.Anything, mock.Anything).Return(createdDomain, nil).Once()

	result, err := svc.CreateSite(ctx, input)

	assert.NoError(t, err)
	assert.False(t, result.Enabled)
}

// UpdateSite tests

func TestSiteService_UpdateSite_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	upstream := "http://localhost:3000"
	existing := &models.Site{
		ID:      siteID,
		Type:    models.SiteTypeReverseProxy,
		Enabled: true,
		Domains: []models.SiteDomain{},
	}

	newType := models.SiteTypeStaticFile
	enabled := false
	input := models.UpdateSiteInput{
		Type:     &newType,
		Upstream: &upstream,
		Enabled:  &enabled,
	}

	repo.EXPECT().GetSite(mock.Anything, siteID).Return(existing, nil).Once()
	repo.EXPECT().UpdateSite(mock.Anything, mock.MatchedBy(func(s *models.Site) bool {
		return s.ID == siteID && s.Type == newType && !s.Enabled
	})).Return(nil).Once()

	result, err := svc.UpdateSite(ctx, siteID, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, newType, result.Type)
	assert.False(t, result.Enabled)
}

func TestSiteService_UpdateSite_NotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSite(mock.Anything, "nonexistent").Return(nil, errors.New("site not found")).Once()

	result, err := svc.UpdateSite(ctx, "nonexistent", models.UpdateSiteInput{})

	assert.Error(t, err)
	assert.Nil(t, result)
}

// DeleteSite tests

func TestSiteService_DeleteSite_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	existing := &models.Site{ID: siteID, Type: models.SiteTypeReverseProxy, Domains: []models.SiteDomain{}}

	repo.EXPECT().GetSite(mock.Anything, siteID).Return(existing, nil).Once()
	repo.EXPECT().DeleteSite(mock.Anything, siteID).Return(nil).Once()

	err := svc.DeleteSite(ctx, siteID)

	assert.NoError(t, err)
}

func TestSiteService_DeleteSite_NotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSite(mock.Anything, "nonexistent").Return(nil, errors.New("site not found")).Once()

	err := svc.DeleteSite(ctx, "nonexistent")

	assert.Error(t, err)
}

// AddSiteDomain tests

func TestSiteService_AddSiteDomain_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	existingSite := &models.Site{ID: siteID, Type: models.SiteTypeReverseProxy, Domains: []models.SiteDomain{}}
	isPrimary := false
	input := models.SiteDomainInput{Domain: "new.example.com", IsPrimary: &isPrimary}
	createdDomain := &models.SiteDomain{
		ID:        "domain-new",
		SiteID:    siteID,
		Domain:    "new.example.com",
		IsPrimary: false,
	}

	repo.EXPECT().GetSite(mock.Anything, siteID).Return(existingSite, nil).Once()
	repo.EXPECT().CreateSiteDomain(mock.Anything, mock.MatchedBy(func(d *models.SiteDomain) bool {
		return d.Domain == "new.example.com" && d.SiteID == siteID && !d.IsPrimary
	})).Return(createdDomain, nil).Once()

	result, err := svc.AddSiteDomain(ctx, siteID, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "new.example.com", result.Domain)
}

func TestSiteService_AddSiteDomain_SiteNotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSite(mock.Anything, "nonexistent").Return(nil, errors.New("site not found")).Once()

	result, err := svc.AddSiteDomain(ctx, "nonexistent", models.SiteDomainInput{Domain: "example.com"})

	assert.Error(t, err)
	assert.Equal(t, "site not found", err.Error())
	assert.Nil(t, result)
}

// RemoveSiteDomain tests

func TestSiteService_RemoveSiteDomain_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	domainID := "domain-id-1"
	existing := &models.SiteDomain{ID: domainID, SiteID: "site-1", Domain: "example.com"}

	repo.EXPECT().GetSiteDomain(mock.Anything, domainID).Return(existing, nil).Once()
	repo.EXPECT().DeleteSiteDomain(mock.Anything, domainID).Return(nil).Once()

	err := svc.RemoveSiteDomain(ctx, domainID)

	assert.NoError(t, err)
}

func TestSiteService_RemoveSiteDomain_NotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSiteDomain(mock.Anything, "nonexistent").Return(nil, errors.New("site domain not found")).Once()

	err := svc.RemoveSiteDomain(ctx, "nonexistent")

	assert.Error(t, err)
}

// SetPrimaryDomain tests

func TestSiteService_SetPrimaryDomain_Success(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	domainID := "domain-id-1"
	siteID := "site-id-1"
	existing := &models.SiteDomain{ID: domainID, SiteID: siteID, Domain: "example.com"}

	repo.EXPECT().GetSiteDomain(mock.Anything, domainID).Return(existing, nil).Once()
	repo.EXPECT().SetPrimaryDomain(mock.Anything, domainID, siteID).Return(nil).Once()

	err := svc.SetPrimaryDomain(ctx, domainID, siteID)

	assert.NoError(t, err)
}

func TestSiteService_SetPrimaryDomain_NotFound(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()

	repo.EXPECT().GetSiteDomain(mock.Anything, "nonexistent").Return(nil, errors.New("site domain not found")).Once()

	err := svc.SetPrimaryDomain(ctx, "nonexistent", "site-id-1")

	assert.Error(t, err)
}

// UpsertSiteSSL tests

func TestSiteService_UpsertSiteSSL_Create(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	email := "admin@example.com"
	input := models.SiteSSLInput{
		Provider: models.SSLProviderLetsEncrypt,
		Email:    &email,
	}
	createdSSL := &models.SiteSSL{
		SiteID:   siteID,
		Provider: models.SSLProviderLetsEncrypt,
		Email:    &email,
	}

	// GetSiteSSL returns nil, nil when no SSL exists
	repo.EXPECT().GetSiteSSL(mock.Anything, siteID).Return(nil, nil).Once()
	repo.EXPECT().CreateSiteSSL(mock.Anything, mock.MatchedBy(func(s *models.SiteSSL) bool {
		return s.SiteID == siteID && s.Provider == models.SSLProviderLetsEncrypt
	})).Return(createdSSL, nil).Once()

	result, err := svc.UpsertSiteSSL(ctx, siteID, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, models.SSLProviderLetsEncrypt, result.Provider)
}

func TestSiteService_UpsertSiteSSL_Update(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"
	email := "new@example.com"
	input := models.SiteSSLInput{
		Provider: models.SSLProviderZeroSSL,
		Email:    &email,
	}
	existingSSL := &models.SiteSSL{
		SiteID:   siteID,
		Provider: models.SSLProviderLetsEncrypt,
	}

	repo.EXPECT().GetSiteSSL(mock.Anything, siteID).Return(existingSSL, nil).Once()
	repo.EXPECT().UpdateSiteSSL(mock.Anything, mock.MatchedBy(func(s *models.SiteSSL) bool {
		return s.SiteID == siteID && s.Provider == models.SSLProviderZeroSSL
	})).Return(nil).Once()

	result, err := svc.UpsertSiteSSL(ctx, siteID, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, models.SSLProviderZeroSSL, result.Provider)
}

func TestSiteService_UpsertSiteSSL_GetError(t *testing.T) {
	repo := NewSiteRepositoryMock(t)
	svc := sitepkg.NewSiteService(repo)

	ctx := context.Background()
	siteID := "site-id-1"

	repo.EXPECT().GetSiteSSL(mock.Anything, siteID).Return(nil, errors.New("db error")).Once()

	result, err := svc.UpsertSiteSSL(ctx, siteID, models.SiteSSLInput{
		Provider: models.SSLProviderInternal,
	})

	assert.Error(t, err)
	assert.Nil(t, result)
}
