import { cacheExchange, createClient, fetchExchange } from '@urql/core';
import { PUBLIC_GQL_URL } from '$env/static/public';
import { AuthApi } from './auth';
import { SiteApi } from './site';
import { UserApi } from './user';

const client = createClient({
  url: PUBLIC_GQL_URL,
  exchanges: [cacheExchange, fetchExchange],
  fetchOptions: {
    credentials: 'include',
  },
});

export const authApi = new AuthApi(client);
export const siteApi = new SiteApi(client);
export const userApi = new UserApi(client);
