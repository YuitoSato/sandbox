import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import path from 'path';

const PROTO_PATH = path.join(process.cwd(), 'proto', 'task', 'task.proto');

const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});

const taskProto = grpc.loadPackageDefinition(packageDefinition) as any;

const TASK_SERVICE_URL = process.env.TASK_SERVICE_URL || 'localhost:50052';

const client = new taskProto.task.TaskService(
  TASK_SERVICE_URL,
  grpc.credentials.createInsecure()
);

export interface Task {
  id: string;
  name: string;
  user_id: string;
  status: string;
  user_name: string;
}

export interface CreateTaskRequest {
  name: string;
  user_id: string;
  status: string;
}

export interface UpdateTaskRequest {
  id: string;
  name: string;
  user_id: string;
  status: string;
}

export function createTask(request: CreateTaskRequest): Promise<Task> {
  return new Promise((resolve, reject) => {
    client.CreateTask(request, (error: any, response: Task) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function getTask(id: string): Promise<Task> {
  return new Promise((resolve, reject) => {
    client.GetTask({ id }, (error: any, response: Task) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function listTasks(): Promise<Task[]> {
  return new Promise((resolve, reject) => {
    client.ListTasks({}, (error: any, response: { tasks: Task[] }) => {
      if (error) {
        reject(error);
      } else {
        resolve(response.tasks || []);
      }
    });
  });
}

export function updateTask(request: UpdateTaskRequest): Promise<Task> {
  return new Promise((resolve, reject) => {
    client.UpdateTask(request, (error: any, response: Task) => {
      if (error) {
        reject(error);
      } else {
        resolve(response);
      }
    });
  });
}

export function deleteTask(id: string): Promise<void> {
  return new Promise((resolve, reject) => {
    client.DeleteTask({ id }, (error: any) => {
      if (error) {
        reject(error);
      } else {
        resolve();
      }
    });
  });
}
