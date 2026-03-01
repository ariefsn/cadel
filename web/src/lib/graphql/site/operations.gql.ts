import { gql } from '@urql/core';

export const GET_SITE = gql`
  query GetSite($id: ID!) {
    site(id: $id) {
      id
      type
      upstream
      staticPath
      enabled
      createdAt
      updatedAt
      domains {
        id
        siteId
        domain
        isPrimary
      }
      ssl {
        siteId
        provider
        customCertPath
        customKeyPath
        email
      }
    }
  }
`;

export const GET_SITES = gql`
  query GetSites {
    sites {
      id
      type
      upstream
      staticPath
      enabled
      createdAt
      updatedAt
      domains {
        id
        siteId
        domain
        isPrimary
      }
      ssl {
        siteId
        provider
        customCertPath
        customKeyPath
        email
      }
    }
  }
`;

export const CREATE_SITE = gql`
  mutation CreateSite($input: CreateSiteInput!) {
    createSite(input: $input) {
      id
      type
      upstream
      staticPath
      enabled
      createdAt
      updatedAt
      domains {
        id
        siteId
        domain
        isPrimary
      }
      ssl {
        siteId
        provider
        customCertPath
        customKeyPath
        email
      }
    }
  }
`;

export const UPDATE_SITE = gql`
  mutation UpdateSite($id: ID!, $input: UpdateSiteInput!) {
    updateSite(id: $id, input: $input) {
      id
      type
      upstream
      staticPath
      enabled
      createdAt
      updatedAt
      domains {
        id
        siteId
        domain
        isPrimary
      }
      ssl {
        siteId
        provider
        customCertPath
        customKeyPath
        email
      }
    }
  }
`;

export const DELETE_SITE = gql`
  mutation DeleteSite($id: ID!) {
    deleteSite(id: $id)
  }
`;

export const ADD_SITE_DOMAIN = gql`
  mutation AddSiteDomain($siteId: ID!, $input: SiteDomainInput!) {
    addSiteDomain(siteId: $siteId, input: $input) {
      id
      siteId
      domain
      isPrimary
    }
  }
`;

export const REMOVE_SITE_DOMAIN = gql`
  mutation RemoveSiteDomain($id: ID!) {
    removeSiteDomain(id: $id)
  }
`;

export const SET_PRIMARY_DOMAIN = gql`
  mutation SetPrimaryDomain($id: ID!, $siteId: ID!) {
    setPrimaryDomain(id: $id, siteId: $siteId)
  }
`;

export const UPSERT_SITE_SSL = gql`
  mutation UpsertSiteSSL($siteId: ID!, $input: SiteSSLInput!) {
    upsertSiteSSL(siteId: $siteId, input: $input) {
      siteId
      provider
      customCertPath
      customKeyPath
      email
    }
  }
`;
