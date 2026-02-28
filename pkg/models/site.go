package models

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"time"
)

type SiteType string

const (
	SiteTypeReverseProxy SiteType = "REVERSE_PROXY"
	SiteTypeStaticFile   SiteType = "STATIC_FILE"
	SiteTypeFileBrowser  SiteType = "FILE_BROWSER"
)

func (e SiteType) MarshalGQL(w io.Writer) {
	fmt.Fprint(w, strconv.Quote(string(e)))
}

func (e *SiteType) UnmarshalGQL(v interface{}) error {
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("enums must be strings")
	}
	*e = SiteType(str)
	switch *e {
	case SiteTypeReverseProxy, SiteTypeStaticFile, SiteTypeFileBrowser:
		return nil
	default:
		return fmt.Errorf("%s is not a valid SiteType", str)
	}
}

type SSLProvider string

const (
	SSLProviderLetsEncrypt SSLProvider = "LETSENCRYPT"
	SSLProviderZeroSSL     SSLProvider = "ZEROSSL"
	SSLProviderCustom      SSLProvider = "CUSTOM"
	SSLProviderInternal    SSLProvider = "INTERNAL"
)

func (e SSLProvider) MarshalGQL(w io.Writer) {
	fmt.Fprint(w, strconv.Quote(string(e)))
}

func (e *SSLProvider) UnmarshalGQL(v interface{}) error {
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("enums must be strings")
	}
	*e = SSLProvider(str)
	switch *e {
	case SSLProviderLetsEncrypt, SSLProviderZeroSSL, SSLProviderCustom, SSLProviderInternal:
		return nil
	default:
		return fmt.Errorf("%s is not a valid SSLProvider", str)
	}
}

type SiteDomain struct {
	ID        string `json:"id" validate:"required"`
	SiteID    string `json:"siteId" validate:"required"`
	Domain    string `json:"domain" validate:"required"`
	IsPrimary bool   `json:"isPrimary"`
}

type SiteSSL struct {
	SiteID         string      `json:"siteId" validate:"required"`
	Provider       SSLProvider `json:"provider" validate:"required"`
	CustomCertPath *string     `json:"customCertPath,omitempty" validate:"omitempty"`
	CustomKeyPath  *string     `json:"customKeyPath,omitempty" validate:"omitempty"`
	Email          *string     `json:"email,omitempty" validate:"omitempty,email"`
}

type Site struct {
	ID         string       `json:"id" validate:"required"`
	Type       SiteType     `json:"type" validate:"required"`
	Upstream   *string      `json:"upstream,omitempty" validate:"omitempty"`
	StaticPath *string      `json:"staticPath,omitempty" validate:"omitempty"`
	Enabled    bool         `json:"enabled"`
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  *time.Time   `json:"updatedAt,omitempty"`
	Domains    []SiteDomain `json:"domains"`
	SSL        *SiteSSL     `json:"ssl,omitempty"`
}

type SiteDomainInput struct {
	Domain    string `json:"domain" validate:"required"`
	IsPrimary *bool  `json:"isPrimary,omitempty" validate:"omitempty"`
}

type SiteSSLInput struct {
	Provider       SSLProvider `json:"provider" validate:"required"`
	CustomCertPath *string     `json:"customCertPath,omitempty" validate:"omitempty"`
	CustomKeyPath  *string     `json:"customKeyPath,omitempty" validate:"omitempty"`
	Email          *string     `json:"email,omitempty" validate:"omitempty,email"`
}

type CreateSiteInput struct {
	Type       SiteType          `json:"type" validate:"required"`
	Upstream   *string           `json:"upstream,omitempty" validate:"omitempty"`
	StaticPath *string           `json:"staticPath,omitempty" validate:"omitempty"`
	Enabled    *bool             `json:"enabled,omitempty" validate:"omitempty"`
	Domains    []SiteDomainInput `json:"domains" validate:"required,min=1"`
	SSL        *SiteSSLInput     `json:"ssl,omitempty" validate:"omitempty"`
}

type UpdateSiteInput struct {
	Type       *SiteType `json:"type,omitempty" validate:"omitempty"`
	Upstream   *string   `json:"upstream,omitempty" validate:"omitempty"`
	StaticPath *string   `json:"staticPath,omitempty" validate:"omitempty"`
	Enabled    *bool     `json:"enabled,omitempty" validate:"omitempty"`
}

type SiteRepository interface {
	GetSite(ctx context.Context, id string) (*Site, error)
	ListSites(ctx context.Context) ([]*Site, error)
	CreateSite(ctx context.Context, site *Site) (*Site, error)
	UpdateSite(ctx context.Context, site *Site) error
	DeleteSite(ctx context.Context, id string) error
	// SiteDomain
	GetSiteDomain(ctx context.Context, id string) (*SiteDomain, error)
	ListSiteDomainsBySite(ctx context.Context, siteID string) ([]SiteDomain, error)
	CreateSiteDomain(ctx context.Context, domain *SiteDomain) (*SiteDomain, error)
	SetPrimaryDomain(ctx context.Context, id, siteID string) error
	DeleteSiteDomain(ctx context.Context, id string) error
	// SiteSSL
	GetSiteSSL(ctx context.Context, siteID string) (*SiteSSL, error)
	CreateSiteSSL(ctx context.Context, ssl *SiteSSL) (*SiteSSL, error)
	UpdateSiteSSL(ctx context.Context, ssl *SiteSSL) error
	DeleteSiteSSL(ctx context.Context, siteID string) error
}

type SiteService interface {
	GetSite(ctx context.Context, id string) (*Site, error)
	ListSites(ctx context.Context) ([]*Site, error)
	CreateSite(ctx context.Context, input CreateSiteInput) (*Site, error)
	UpdateSite(ctx context.Context, id string, input UpdateSiteInput) (*Site, error)
	DeleteSite(ctx context.Context, id string) error
	AddSiteDomain(ctx context.Context, siteID string, input SiteDomainInput) (*SiteDomain, error)
	RemoveSiteDomain(ctx context.Context, id string) error
	SetPrimaryDomain(ctx context.Context, id, siteID string) error
	UpsertSiteSSL(ctx context.Context, siteID string, input SiteSSLInput) (*SiteSSL, error)
}
