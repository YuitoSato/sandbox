import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import path from 'path';

const PROTO_PATH = path.join(process.cwd(), 'proto', 'comment', 'comment.proto');

const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: false,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});

const commentProto = grpc.loadPackageDefinition(packageDefinition) as any;

const getClient = () => {
  const serviceUrl = process.env.COMMENT_SERVICE_URL || 'localhost:50053';
  return new commentProto.comment.CommentService(
    serviceUrl,
    grpc.credentials.createInsecure()
  );
};

export interface Comment {
  id: string;
  user_id: string;
  task_id: string;
  content: string;
  user_name: string;
  task_name: string;
}

export async function createComment(data: { user_id: string; task_id: string; content: string }): Promise<Comment> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.createComment(
      { userId: data.user_id, taskId: data.task_id, content: data.content },
      (error: Error | null, response: any) => {
        if (error) {
          reject(error);
        } else {
          resolve({
            id: response.id,
            user_id: response.userId,
            task_id: response.taskId,
            content: response.content,
            user_name: response.userName,
            task_name: response.taskName,
          });
        }
      }
    );
  });
}

export async function getComment(id: string): Promise<Comment> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.getComment({ id }, (error: Error | null, response: any) => {
      if (error) {
        reject(error);
      } else {
        resolve({
          id: response.id,
          user_id: response.userId,
          task_id: response.taskId,
          content: response.content,
          user_name: response.userName,
          task_name: response.taskName,
        });
      }
    });
  });
}

export async function listComments(): Promise<Comment[]> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.listComments({}, (error: Error | null, response: any) => {
      if (error) {
        reject(error);
      } else {
        resolve(
          (response.comments || []).map((c: any) => ({
            id: c.id,
            user_id: c.userId,
            task_id: c.taskId,
            content: c.content,
            user_name: c.userName,
            task_name: c.taskName,
          }))
        );
      }
    });
  });
}

export async function listCommentsByTask(taskId: string): Promise<Comment[]> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.listCommentsByTask({ taskId }, (error: Error | null, response: any) => {
      if (error) {
        reject(error);
      } else {
        resolve(
          (response.comments || []).map((c: any) => ({
            id: c.id,
            user_id: c.userId,
            task_id: c.taskId,
            content: c.content,
            user_name: c.userName,
            task_name: c.taskName,
          }))
        );
      }
    });
  });
}

export async function updateComment(data: { id: string; content: string }): Promise<Comment> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.updateComment(
      { id: data.id, content: data.content },
      (error: Error | null, response: any) => {
        if (error) {
          reject(error);
        } else {
          resolve({
            id: response.id,
            user_id: response.userId,
            task_id: response.taskId,
            content: response.content,
            user_name: response.userName,
            task_name: response.taskName,
          });
        }
      }
    );
  });
}

export async function deleteComment(id: string): Promise<void> {
  const client = getClient();
  return new Promise((resolve, reject) => {
    client.deleteComment({ id }, (error: Error | null) => {
      if (error) {
        reject(error);
      } else {
        resolve();
      }
    });
  });
}
