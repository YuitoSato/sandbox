export default function Home() {
  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="text-center">
        <h1 className="text-4xl font-bold text-gray-900 mb-4">
          Microservice Sandbox
        </h1>
        <p className="text-lg text-gray-600 mb-8">
          A demo application with User and Task microservices
        </p>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 max-w-4xl mx-auto">
          <a
            href="/users"
            className="block p-6 bg-white rounded-lg border border-gray-200 shadow-md hover:bg-gray-50"
          >
            <h2 className="mb-2 text-2xl font-bold tracking-tight text-gray-900">
              Users
            </h2>
            <p className="font-normal text-gray-700">
              Manage users - Create, Read, Update, Delete
            </p>
          </a>
          <a
            href="/tasks"
            className="block p-6 bg-white rounded-lg border border-gray-200 shadow-md hover:bg-gray-50"
          >
            <h2 className="mb-2 text-2xl font-bold tracking-tight text-gray-900">
              Tasks
            </h2>
            <p className="font-normal text-gray-700">
              Manage tasks - Create, Read, Update, Delete
            </p>
          </a>
          <a
            href="/comments"
            className="block p-6 bg-white rounded-lg border border-gray-200 shadow-md hover:bg-gray-50"
          >
            <h2 className="mb-2 text-2xl font-bold tracking-tight text-gray-900">
              Comments
            </h2>
            <p className="font-normal text-gray-700">
              Manage comments on tasks
            </p>
          </a>
        </div>
      </div>
    </div>
  )
}
