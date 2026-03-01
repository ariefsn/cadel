import type { Client } from '@urql/core';
import type {
  ChangePasswordMutation,
  ChangePasswordMutationVariables,
  ForgotPasswordMutation,
  ForgotPasswordMutationVariables,
  LoginMutation,
  LoginMutationVariables,
  LogoutMutation,
  RefreshTokenMutation,
  RegisterMutation,
  RegisterMutationVariables,
  ResetPasswordMutation,
  ResetPasswordMutationVariables,
} from '$lib/graphql/generated';
import type { ChangePasswordInput, LoginInput, RegisterInput } from '$lib/graphql/generated';
import {
  CHANGE_PASSWORD,
  FORGOT_PASSWORD,
  LOGIN,
  LOGOUT,
  REFRESH_TOKEN,
  REGISTER,
  RESET_PASSWORD,
} from './operations.gql';

export class AuthApi {
  client: Client;

  constructor(client: Client) {
    this.client = client;
  }

  login(input: LoginInput) {
    return this.client.mutation<LoginMutation, LoginMutationVariables>(LOGIN, { input });
  }

  register(input: RegisterInput) {
    return this.client.mutation<RegisterMutation, RegisterMutationVariables>(REGISTER, { input });
  }

  logout() {
    return this.client.mutation<LogoutMutation, Record<string, never>>(LOGOUT, {});
  }

  refreshToken() {
    return this.client.mutation<RefreshTokenMutation, Record<string, never>>(REFRESH_TOKEN, {});
  }

  changePassword(input: ChangePasswordInput) {
    return this.client.mutation<ChangePasswordMutation, ChangePasswordMutationVariables>(
      CHANGE_PASSWORD,
      { input }
    );
  }

  forgotPassword(email: string) {
    return this.client.mutation<ForgotPasswordMutation, ForgotPasswordMutationVariables>(
      FORGOT_PASSWORD,
      { email }
    );
  }

  resetPassword(token: string, newPassword: string) {
    return this.client.mutation<ResetPasswordMutation, ResetPasswordMutationVariables>(
      RESET_PASSWORD,
      { token, newPassword }
    );
  }
}
