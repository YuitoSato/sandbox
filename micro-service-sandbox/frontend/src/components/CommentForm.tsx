'use client';

import { useState } from 'react';

interface User {
  id: string;
  name: string;
}

interface Task {
  id: string;
  name: string;
}

interface CommentFormProps {
  users: User[];
  tasks: Task[];
  onSubmit: (data: { user_id: string; task_id: string; content: string }) => Promise<void>;
}

export default function CommentForm({ users, tasks, onSubmit }: CommentFormProps) {
  const [userId, setUserId] = useState(users[0]?.id || '');
  const [taskId, setTaskId] = useState(tasks[0]?.id || '');
  const [content, setContent] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!userId || !taskId || !content.trim()) return;

    setLoading(true);
    try {
      await onSubmit({ user_id: userId, task_id: taskId, content: content.trim() });
      setContent('');
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div>
        <label htmlFor="user" className="block text-sm font-medium text-gray-700">
          User
        </label>
        <select
          id="user"
          value={userId}
          onChange={(e) => setUserId(e.target.value)}
          className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm border p-2"
          required
        >
          {users.map((user) => (
            <option key={user.id} value={user.id}>
              {user.name}
            </option>
          ))}
        </select>
      </div>

      <div>
        <label htmlFor="task" className="block text-sm font-medium text-gray-700">
          Task
        </label>
        <select
          id="task"
          value={taskId}
          onChange={(e) => setTaskId(e.target.value)}
          className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm border p-2"
          required
        >
          {tasks.map((task) => (
            <option key={task.id} value={task.id}>
              {task.name}
            </option>
          ))}
        </select>
      </div>

      <div>
        <label htmlFor="content" className="block text-sm font-medium text-gray-700">
          Comment
        </label>
        <textarea
          id="content"
          value={content}
          onChange={(e) => setContent(e.target.value)}
          rows={3}
          className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm border p-2"
          placeholder="Enter your comment..."
          required
        />
      </div>

      <button
        type="submit"
        disabled={loading || !content.trim()}
        className="inline-flex justify-center rounded-md border border-transparent bg-indigo-600 py-2 px-4 text-sm font-medium text-white shadow-sm hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 disabled:opacity-50"
      >
        {loading ? 'Adding...' : 'Add Comment'}
      </button>
    </form>
  );
}
