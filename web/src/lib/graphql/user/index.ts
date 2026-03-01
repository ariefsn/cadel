import type { Client } from '@urql/core';
import type {
  CreateUserMutation,
  CreateUserMutationVariables,
  DeleteUserMutation,
  DeleteUserMutationVariables,
  GetUserQuery,
  GetUserQueryVariables,
  GetUsersQuery,
  UpdateUserMutation,
  UpdateUserMutationVariables,
} from '$lib/graphql/generated';
import type { CreateUserInput, UpdateUserInput } from '$lib/graphql/generated';
import { CREATE_USER, DELETE_USER, GET_USER, GET_USERS, UPDATE_USER } from './operations.gql';

export class UserApi {
  client: Client;

  constructor(client: Client) {
    this.client = client;
  }

  getUser(id: string) {
    return this.client.query<GetUserQuery, GetUserQueryVariables>(GET_USER, { id });
  }

  getUsers() {
    return this.client.query<GetUsersQuery, Record<string, never>>(GET_USERS, {});
  }

  createUser(input: CreateUserInput) {
    return this.client.mutation<CreateUserMutation, CreateUserMutationVariables>(CREATE_USER, {
      input,
    });
  }

  updateUser(id: string, input: UpdateUserInput) {
    return this.client.mutation<UpdateUserMutation, UpdateUserMutationVariables>(UPDATE_USER, {
      id,
      input,
    });
  }

  deleteUser(id: string) {
    return this.client.mutation<DeleteUserMutation, DeleteUserMutationVariables>(DELETE_USER, {
      id,
    });
  }
}
