'use client';

import { useState } from 'react';

interface Comment {
  id: string;
  user_id: string;
  task_id: string;
  content: string;
  user_name: string;
  task_name: string;
}

interface CommentListProps {
  comments: Comment[];
  onDelete: (id: string) => Promise<void>;
  onUpdate: (id: string, data: { content: string }) => Promise<void>;
}

export default function CommentList({ comments, onDelete, onUpdate }: CommentListProps) {
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editContent, setEditContent] = useState('');
  const [loading, setLoading] = useState(false);

  const startEdit = (comment: Comment) => {
    setEditingId(comment.id);
    setEditContent(comment.content);
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditContent('');
  };

  const handleUpdate = async (id: string) => {
    if (!editContent.trim()) return;
    setLoading(true);
    try {
      await onUpdate(id, { content: editContent.trim() });
      cancelEdit();
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (confirm('Are you sure you want to delete this comment?')) {
      setLoading(true);
      try {
        await onDelete(id);
      } finally {
        setLoading(false);
      }
    }
  };

  if (comments.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        No comments found. Add one above!
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {comments.map((comment) => (
        <div key={comment.id} className="bg-gray-50 rounded-lg p-4">
          {editingId === comment.id ? (
            <div className="space-y-3">
              <textarea
                value={editContent}
                onChange={(e) => setEditContent(e.target.value)}
                rows={3}
                className="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm border p-2"
              />
              <div className="flex space-x-2">
                <button
                  onClick={() => handleUpdate(comment.id)}
                  disabled={loading || !editContent.trim()}
                  className="text-sm text-indigo-600 hover:text-indigo-900 disabled:opacity-50"
                >
                  Save
                </button>
                <button
                  onClick={cancelEdit}
                  className="text-sm text-gray-600 hover:text-gray-900"
                >
                  Cancel
                </button>
              </div>
            </div>
          ) : (
            <>
              <div className="flex justify-between items-start">
                <div>
                  <div className="flex items-center space-x-2 mb-1">
                    <span className="font-medium text-gray-900">
                      {comment.user_name || 'Unknown User'}
                    </span>
                    <span className="text-gray-400">on</span>
                    <span className="text-indigo-600 font-medium">
                      {comment.task_name || 'Unknown Task'}
                    </span>
                  </div>
                  <p className="text-gray-700 whitespace-pre-wrap">{comment.content}</p>
                </div>
                <div className="flex space-x-2 ml-4">
                  <button
                    onClick={() => startEdit(comment)}
                    className="text-sm text-indigo-600 hover:text-indigo-900"
                  >
                    Edit
                  </button>
                  <button
                    onClick={() => handleDelete(comment.id)}
                    disabled={loading}
                    className="text-sm text-red-600 hover:text-red-900 disabled:opacity-50"
                  >
                    Delete
                  </button>
                </div>
              </div>
            </>
          )}
        </div>
      ))}
    </div>
  );
}
