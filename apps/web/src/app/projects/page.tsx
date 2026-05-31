export default function ProjectsPage() {
  return (
    <main className="min-h-screen bg-surface px-6 py-6">
      <div className="mx-auto max-w-7xl">
        <div className="flex items-center justify-between border-b border-slate-200 pb-4">
          <div>
            <h1 className="text-xl font-semibold text-ink">工程管理</h1>
            <p className="mt-1 text-sm text-slate-500">后续将在这里接入工程列表、新建、复制、删除和导出入口。</p>
          </div>
          <button className="rounded-md bg-emerald-600 px-4 py-2 text-sm font-medium text-white">新建工程</button>
        </div>
      </div>
    </main>
  );
}
