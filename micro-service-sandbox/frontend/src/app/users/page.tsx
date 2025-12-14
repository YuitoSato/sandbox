import { revalidatePath } from 'next/cache';
import UserForm from '@/components/UserForm';
import UserList from '@/components/UserList';
import { listUsers, createUser, updateUser, deleteUser } from '@/lib/grpc/user-client';

export const dynamic = 'force-dynamic';

async function getUsers() {
  try {
    return await listUsers();
  } catch (error) {
    console.error('Failed to fetch users:', error);
    return [];
  }
}

export default async function UsersPage() {
  const users = await getUsers();

  async function handleCreate(data: { name: string; email: string }) {
    'use server';
    await createUser(data);
    revalidatePath('/users');
  }

  async function handleUpdate(id: string, data: { name: string; email: string }) {
    'use server';
    await updateUser({ id, ...data });
    revalidatePath('/users');
  }

  async function handleDelete(id: string) {
    'use server';
    await deleteUser(id);
    revalidatePath('/users');
  }

  return (
    <div className="px-4 sm:px-0">
      <div className="sm:flex sm:items-center mb-8">
        <div className="sm:flex-auto">
          <h1 className="text-2xl font-bold text-gray-900">Users</h1>
          <p className="mt-2 text-sm text-gray-700">
            Manage users in the system
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-1">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Create User</h2>
            <UserForm onSubmit={handleCreate} />
          </div>
        </div>

        <div className="lg:col-span-2">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">User List</h2>
            <UserList users={users} onDelete={handleDelete} onUpdate={handleUpdate} />
          </div>
        </div>
      </div>
    </div>
  );
}
