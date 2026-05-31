import { ArrowRight, Boxes, FileSpreadsheet, Ruler } from "lucide-react";

const workflow = ["创建工程", "导入 Excel", "配置参数", "自动设计", "手工调整", "DXF 导出"];

export default function Home() {
  return (
    <main className="min-h-screen bg-surface">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
          <div>
            <h1 className="text-xl font-semibold text-ink">PV 光伏板自动设计系统</h1>
            <p className="mt-1 text-sm text-slate-500">面向运营商站点勘测数据的方案级自动布放工具</p>
          </div>
          <a
            className="inline-flex items-center gap-2 rounded-md bg-emerald-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-emerald-700"
            href="/projects"
          >
            工程管理
            <ArrowRight size={16} />
          </a>
        </div>
      </header>

      <section className="mx-auto grid max-w-7xl gap-6 px-6 py-8 lg:grid-cols-[1.2fr_0.8fr]">
        <div className="rounded-lg border border-slate-200 bg-white p-6">
          <h2 className="text-base font-semibold text-ink">MVP 主流程</h2>
          <div className="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {workflow.map((item, index) => (
              <div key={item} className="rounded-md border border-slate-200 bg-slate-50 p-4">
                <div className="text-xs font-medium text-emerald-700">Step {index + 1}</div>
                <div className="mt-2 text-sm font-semibold text-slate-800">{item}</div>
              </div>
            ))}
          </div>
        </div>

        <div className="grid gap-4">
          <InfoCard icon={<FileSpreadsheet size={20} />} title="Excel 导入" text="解析 boundary 与存量对象 Polygon 坐标。" />
          <InfoCard icon={<Boxes size={20} />} title="2.5D 设计" text="基于平面多边形和高度完成自动布放。" />
          <InfoCard icon={<Ruler size={20} />} title="DXF 导出" text="输出方案级平面图和关键文字标注。" />
        </div>
      </section>
    </main>
  );
}

function InfoCard({ icon, title, text }: { icon: React.ReactNode; title: string; text: string }) {
  return (
    <div className="rounded-lg border border-slate-200 bg-white p-5">
      <div className="flex items-center gap-3">
        <span className="flex h-9 w-9 items-center justify-center rounded-md bg-emerald-50 text-emerald-700">
          {icon}
        </span>
        <div>
          <h3 className="text-sm font-semibold text-slate-800">{title}</h3>
          <p className="mt-1 text-sm text-slate-500">{text}</p>
        </div>
      </div>
    </div>
  );
}
