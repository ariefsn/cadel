import type { Client } from '@urql/core';
import type {
  AddSiteDomainMutation,
  AddSiteDomainMutationVariables,
  CreateSiteMutation,
  CreateSiteMutationVariables,
  DeleteSiteMutation,
  DeleteSiteMutationVariables,
  GetSiteQuery,
  GetSiteQueryVariables,
  GetSitesQuery,
  RemoveSiteDomainMutation,
  RemoveSiteDomainMutationVariables,
  SetPrimaryDomainMutation,
  SetPrimaryDomainMutationVariables,
  UpdateSiteMutation,
  UpdateSiteMutationVariables,
  UpsertSiteSslMutation,
  UpsertSiteSslMutationVariables,
} from '$lib/graphql/generated';
import type { CreateSiteInput, SiteDomainInput, SiteSslInput, UpdateSiteInput } from '$lib/graphql/generated';
import {
  ADD_SITE_DOMAIN,
  CREATE_SITE,
  DELETE_SITE,
  GET_SITE,
  GET_SITES,
  REMOVE_SITE_DOMAIN,
  SET_PRIMARY_DOMAIN,
  UPDATE_SITE,
  UPSERT_SITE_SSL,
} from './operations.gql';

export class SiteApi {
  client: Client;

  constructor(client: Client) {
    this.client = client;
  }

  getSite(id: string) {
    return this.client.query<GetSiteQuery, GetSiteQueryVariables>(GET_SITE, { id });
  }

  getSites() {
    return this.client.query<GetSitesQuery, Record<string, never>>(GET_SITES, {});
  }

  createSite(input: CreateSiteInput) {
    return this.client.mutation<CreateSiteMutation, CreateSiteMutationVariables>(CREATE_SITE, {
      input,
    });
  }

  updateSite(id: string, input: UpdateSiteInput) {
    return this.client.mutation<UpdateSiteMutation, UpdateSiteMutationVariables>(UPDATE_SITE, {
      id,
      input,
    });
  }

  deleteSite(id: string) {
    return this.client.mutation<DeleteSiteMutation, DeleteSiteMutationVariables>(DELETE_SITE, {
      id,
    });
  }

  addSiteDomain(siteId: string, input: SiteDomainInput) {
    return this.client.mutation<AddSiteDomainMutation, AddSiteDomainMutationVariables>(
      ADD_SITE_DOMAIN,
      { siteId, input }
    );
  }

  removeSiteDomain(id: string) {
    return this.client.mutation<RemoveSiteDomainMutation, RemoveSiteDomainMutationVariables>(
      REMOVE_SITE_DOMAIN,
      { id }
    );
  }

  setPrimaryDomain(id: string, siteId: string) {
    return this.client.mutation<SetPrimaryDomainMutation, SetPrimaryDomainMutationVariables>(
      SET_PRIMARY_DOMAIN,
      { id, siteId }
    );
  }

  upsertSiteSSL(siteId: string, input: SiteSslInput) {
    return this.client.mutation<UpsertSiteSslMutation, UpsertSiteSslMutationVariables>(
      UPSERT_SITE_SSL,
      { siteId, input }
    );
  }
}
