package site

import (
	"context"
	"database/sql"
	"errors"

	db "github.com/ariefsn/cadel/db/generated"
	"github.com/ariefsn/cadel/pkg/models"
)

type siteRepository struct {
	q *db.Queries
}

func NewSiteRepository(q *db.Queries) models.SiteRepository {
	return &siteRepository{q: q}
}

func (r *siteRepository) GetSite(ctx context.Context, id string) (*models.Site, error) {
	row, err := r.q.GetSite(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("site not found")
		}
		return nil, err
	}
	site := toSiteModel(row)
	if domains, err := r.ListSiteDomainsBySite(ctx, id); err == nil {
		site.Domains = domains
	}
	if ssl, err := r.GetSiteSSL(ctx, id); err == nil {
		site.SSL = ssl
	}
	return site, nil
}

func (r *siteRepository) ListSites(ctx context.Context) ([]*models.Site, error) {
	rows, err := r.q.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	sites := make([]*models.Site, 0, len(rows))
	for _, row := range rows {
		site := toSiteModel(row)
		if domains, err := r.ListSiteDomainsBySite(ctx, site.ID); err == nil {
			site.Domains = domains
		}
		if ssl, err := r.GetSiteSSL(ctx, site.ID); err == nil {
			site.SSL = ssl
		}
		sites = append(sites, site)
	}
	return sites, nil
}

func (r *siteRepository) CreateSite(ctx context.Context, site *models.Site) (*models.Site, error) {
	row, err := r.q.CreateSite(ctx, db.CreateSiteParams{
		ID:         site.ID,
		Type:       string(site.Type),
		Upstream:   sql.NullString{String: derefStr(site.Upstream), Valid: site.Upstream != nil},
		StaticPath: sql.NullString{String: derefStr(site.StaticPath), Valid: site.StaticPath != nil},
		Enabled:    sql.NullInt64{Int64: boolToInt64(site.Enabled), Valid: true},
	})
	if err != nil {
		return nil, err
	}
	return toSiteModel(row), nil
}

func (r *siteRepository) UpdateSite(ctx context.Context, site *models.Site) error {
	return r.q.UpdateSite(ctx, db.UpdateSiteParams{
		ID:         site.ID,
		Type:       string(site.Type),
		Upstream:   sql.NullString{String: derefStr(site.Upstream), Valid: site.Upstream != nil},
		StaticPath: sql.NullString{String: derefStr(site.StaticPath), Valid: site.StaticPath != nil},
		Enabled:    sql.NullInt64{Int64: boolToInt64(site.Enabled), Valid: true},
	})
}

func (r *siteRepository) DeleteSite(ctx context.Context, id string) error {
	return r.q.DeleteSite(ctx, id)
}

func (r *siteRepository) GetSiteDomain(ctx context.Context, id string) (*models.SiteDomain, error) {
	row, err := r.q.GetSiteDomain(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("site domain not found")
		}
		return nil, err
	}
	return toSiteDomainModel(row), nil
}

func (r *siteRepository) ListSiteDomainsBySite(ctx context.Context, siteID string) ([]models.SiteDomain, error) {
	rows, err := r.q.ListSiteDomainsBySite(ctx, siteID)
	if err != nil {
		return nil, err
	}
	domains := make([]models.SiteDomain, 0, len(rows))
	for _, row := range rows {
		domains = append(domains, *toSiteDomainModel(row))
	}
	return domains, nil
}

func (r *siteRepository) CreateSiteDomain(ctx context.Context, domain *models.SiteDomain) (*models.SiteDomain, error) {
	row, err := r.q.CreateSiteDomain(ctx, db.CreateSiteDomainParams{
		ID:        domain.ID,
		SiteID:    domain.SiteID,
		Domain:    domain.Domain,
		IsPrimary: sql.NullInt64{Int64: boolToInt64(domain.IsPrimary), Valid: true},
	})
	if err != nil {
		return nil, err
	}
	return toSiteDomainModel(row), nil
}

func (r *siteRepository) SetPrimaryDomain(ctx context.Context, id, siteID string) error {
	return r.q.SetPrimaryDomain(ctx, db.SetPrimaryDomainParams{
		ID:     id,
		SiteID: siteID,
	})
}

func (r *siteRepository) DeleteSiteDomain(ctx context.Context, id string) error {
	return r.q.DeleteSiteDomain(ctx, id)
}

func (r *siteRepository) GetSiteSSL(ctx context.Context, siteID string) (*models.SiteSSL, error) {
	row, err := r.q.GetSiteSSL(ctx, siteID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return toSiteSSLModel(row), nil
}

func (r *siteRepository) CreateSiteSSL(ctx context.Context, ssl *models.SiteSSL) (*models.SiteSSL, error) {
	row, err := r.q.CreateSiteSSL(ctx, db.CreateSiteSSLParams{
		SiteID:         ssl.SiteID,
		Provider:       string(ssl.Provider),
		CustomCertPath: sql.NullString{String: derefStr(ssl.CustomCertPath), Valid: ssl.CustomCertPath != nil},
		CustomKeyPath:  sql.NullString{String: derefStr(ssl.CustomKeyPath), Valid: ssl.CustomKeyPath != nil},
		Email:          sql.NullString{String: derefStr(ssl.Email), Valid: ssl.Email != nil},
	})
	if err != nil {
		return nil, err
	}
	return toSiteSSLModel(row), nil
}

func (r *siteRepository) UpdateSiteSSL(ctx context.Context, ssl *models.SiteSSL) error {
	return r.q.UpdateSiteSSL(ctx, db.UpdateSiteSSLParams{
		SiteID:         ssl.SiteID,
		Provider:       string(ssl.Provider),
		CustomCertPath: sql.NullString{String: derefStr(ssl.CustomCertPath), Valid: ssl.CustomCertPath != nil},
		CustomKeyPath:  sql.NullString{String: derefStr(ssl.CustomKeyPath), Valid: ssl.CustomKeyPath != nil},
		Email:          sql.NullString{String: derefStr(ssl.Email), Valid: ssl.Email != nil},
	})
}

func (r *siteRepository) DeleteSiteSSL(ctx context.Context, siteID string) error {
	return r.q.DeleteSiteSSL(ctx, siteID)
}

func toSiteModel(s db.Site) *models.Site {
	m := &models.Site{
		ID:      s.ID,
		Type:    models.SiteType(s.Type),
		Enabled: s.Enabled.Int64 == 1,
		Domains: []models.SiteDomain{},
	}
	if s.Upstream.Valid {
		m.Upstream = &s.Upstream.String
	}
	if s.StaticPath.Valid {
		m.StaticPath = &s.StaticPath.String
	}
	if s.CreatedAt.Valid {
		m.CreatedAt = s.CreatedAt.Time
	}
	if s.UpdatedAt.Valid {
		m.UpdatedAt = &s.UpdatedAt.Time
	}
	return m
}

func toSiteDomainModel(d db.SiteDomain) *models.SiteDomain {
	return &models.SiteDomain{
		ID:        d.ID,
		SiteID:    d.SiteID,
		Domain:    d.Domain,
		IsPrimary: d.IsPrimary.Int64 == 1,
	}
}

func toSiteSSLModel(s db.SiteSsl) *models.SiteSSL {
	m := &models.SiteSSL{
		SiteID:   s.SiteID,
		Provider: models.SSLProvider(s.Provider),
	}
	if s.CustomCertPath.Valid {
		m.CustomCertPath = &s.CustomCertPath.String
	}
	if s.CustomKeyPath.Valid {
		m.CustomKeyPath = &s.CustomKeyPath.String
	}
	if s.Email.Valid {
		m.Email = &s.Email.String
	}
	return m
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func boolToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}
