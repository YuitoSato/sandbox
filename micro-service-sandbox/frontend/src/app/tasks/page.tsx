import { revalidatePath } from 'next/cache';
import TaskForm from '@/components/TaskForm';
import TaskList from '@/components/TaskList';
import { listTasks, createTask, updateTask, deleteTask } from '@/lib/grpc/task-client';
import { listUsers } from '@/lib/grpc/user-client';

export const dynamic = 'force-dynamic';

async function getTasks() {
  try {
    return await listTasks();
  } catch (error) {
    console.error('Failed to fetch tasks:', error);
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

export default async function TasksPage() {
  const [tasks, users] = await Promise.all([getTasks(), getUsers()]);

  async function handleCreate(data: { name: string; user_id: string; status: string }) {
    'use server';
    await createTask(data);
    revalidatePath('/tasks');
  }

  async function handleUpdate(id: string, data: { name: string; user_id: string; status: string }) {
    'use server';
    await updateTask({ id, ...data });
    revalidatePath('/tasks');
  }

  async function handleDelete(id: string) {
    'use server';
    await deleteTask(id);
    revalidatePath('/tasks');
  }

  return (
    <div className="px-4 sm:px-0">
      <div className="sm:flex sm:items-center mb-8">
        <div className="sm:flex-auto">
          <h1 className="text-2xl font-bold text-gray-900">Tasks</h1>
          <p className="mt-2 text-sm text-gray-700">
            Manage tasks in the system
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-1">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Create Task</h2>
            {users.length === 0 ? (
              <p className="text-gray-500 text-sm">
                No users available. <a href="/users" className="text-indigo-600 hover:text-indigo-900">Create a user</a> first.
              </p>
            ) : (
              <TaskForm users={users} onSubmit={handleCreate} />
            )}
          </div>
        </div>

        <div className="lg:col-span-2">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Task List</h2>
            <TaskList tasks={tasks} users={users} onDelete={handleDelete} onUpdate={handleUpdate} />
          </div>
        </div>
      </div>
    </div>
  );
}
