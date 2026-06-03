export function DocsGatewayCallout() {
  return (
    <section className="glass relative mt-6 overflow-hidden rounded-2xl border-accent/20 p-4 sm:mt-8 sm:p-5">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_12%_20%,var(--accent-glow),transparent_34%),linear-gradient(115deg,transparent,rgba(255,255,255,0.04),transparent)]" />
      <div className="pointer-events-none absolute -right-10 -top-16 h-36 w-36 rounded-full border border-accent/20 bg-accent/10 blur-2xl" />
      <div className="relative flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="min-w-0">
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-accent">Open Platform Relay</p>
          <h2 className="mt-2 font-display text-xl font-bold tracking-wide text-text-primary sm:text-2xl">
            需要 API 文档、接入教程或功能说明？
          </h2>
          <p className="mt-2 max-w-3xl text-sm leading-6 text-text-secondary">
            当前页面仅保留服务器状态展示。开发者文档、开放接口网关、探针部署指南已迁移到独立站点。
          </p>
        </div>
        <a
          href="https://wwv.pawn.eu.org"
          target="_blank"
          rel="noopener noreferrer"
          className="group relative inline-flex shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-accent/40 bg-accent/10 px-5 py-3 font-display text-sm font-bold uppercase tracking-[0.18em] text-accent shadow-[0_0_24px_var(--accent-glow)] transition hover:-translate-y-0.5 hover:border-accent hover:bg-accent/15"
        >
          <span className="absolute inset-0 translate-x-[-110%] bg-gradient-to-r from-transparent via-white/20 to-transparent transition duration-700 group-hover:translate-x-[110%]" />
          <span className="relative">Enter Gateway →</span>
        </a>
      </div>
    </section>
  );
}
