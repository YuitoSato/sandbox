import { revalidatePath } from 'next/cache';
import CommentForm from '@/components/CommentForm';
import CommentList from '@/components/CommentList';
import { listComments, createComment, updateComment, deleteComment } from '@/lib/grpc/comment-client';
import { listUsers } from '@/lib/grpc/user-client';
import { listTasks } from '@/lib/grpc/task-client';

export const dynamic = 'force-dynamic';

async function getComments() {
  try {
    return await listComments();
  } catch (error) {
    console.error('Failed to fetch comments:', error);
    return [];
  }
}

async function getUsers() {
  try {
    return await listUsers();
  } catch (error) {
    console.error('Failed to fetch users:', error);
    return [];
  }
}

async function getTasks() {
  try {
    return await listTasks();
  } catch (error) {
    console.error('Failed to fetch tasks:', error);
    return [];
  }
}

export default async function CommentsPage() {
  const [comments, users, tasks] = await Promise.all([getComments(), getUsers(), getTasks()]);

  async function handleCreate(data: { user_id: string; task_id: string; content: string }) {
    'use server';
    await createComment(data);
    revalidatePath('/comments');
  }

  async function handleUpdate(id: string, data: { content: string }) {
    'use server';
    await updateComment({ id, ...data });
    revalidatePath('/comments');
  }

  async function handleDelete(id: string) {
    'use server';
    await deleteComment(id);
    revalidatePath('/comments');
  }

  return (
    <div className="px-4 sm:px-0">
      <div className="sm:flex sm:items-center mb-8">
        <div className="sm:flex-auto">
          <h1 className="text-2xl font-bold text-gray-900">Comments</h1>
          <p className="mt-2 text-sm text-gray-700">
            Manage comments on tasks
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-1">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Add Comment</h2>
            {users.length === 0 || tasks.length === 0 ? (
              <p className="text-gray-500 text-sm">
                {users.length === 0 && <span>No users available. <a href="/users" className="text-indigo-600 hover:text-indigo-900">Create a user</a> first.<br /></span>}
                {tasks.length === 0 && <span>No tasks available. <a href="/tasks" className="text-indigo-600 hover:text-indigo-900">Create a task</a> first.</span>}
              </p>
            ) : (
              <CommentForm users={users} tasks={tasks} onSubmit={handleCreate} />
            )}
          </div>
        </div>

        <div className="lg:col-span-2">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Comment List</h2>
            <CommentList comments={comments} onDelete={handleDelete} onUpdate={handleUpdate} />
          </div>
        </div>
      </div>
    </div>
  );
}
