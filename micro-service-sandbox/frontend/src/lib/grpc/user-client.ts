import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import path from 'path';

const PROTO_PATH = path.join(process.cwd(), 'proto', 'user', 'user.proto');

const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});

const userProto = grpc.loadPackageDefinition(packageDefinition) as any;

const USER_SERVICE_URL = process.env.USER_SERVICE_URL || 'localhost:50051';

const client = new userProto.user.UserService(
  USER_SERVICE_URL,
  grpc.credentials.createInsecure()
);

export interface User {
  id: string;
  name: string;
  email: string;
}

export interface CreateUserRequest {
  name: string;
  email: string;
}

export interface UpdateUserRequest {
  id: string;
  name: string;
  email: string;
}

export function createUser(request: CreateUserRequest): Promise<User> {
  return new Promise((resolve, reject) => {
    client.CreateUser(request, (error: any, response: User) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function getUser(id: string): Promise<User> {
  return new Promise((resolve, reject) => {
    client.GetUser({ id }, (error: any, response: User) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function listUsers(): Promise<User[]> {
  return new Promise((resolve, reject) => {
    client.ListUsers({}, (error: any, response: { users: User[] }) => {
      if (error) {
        reject(error);
      } else {
        resolve(response.users || []);
      }
    });
  });
}

export function updateUser(request: UpdateUserRequest): Promise<User> {
  return new Promise((resolve, reject) => {
    client.UpdateUser(request, (error: any, response: User) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function deleteUser(id: string): Promise<void> {
  return new Promise((resolve, reject) => {
    client.DeleteUser({ id }, (error: any) => {
      if (error) {
        reject(error);
      } else {
        resolve();
      }
    });
  });
}
