import { usePortalState } from "../../app/portalContext";

export function OverviewPage() {
  const { connectionProfile } = usePortalState();

  return (
    <section className="overview-grid">
      <article className="panel-card panel-card-hero">
        <p className="panel-eyebrow">总览</p>
        <h2>一体化门户</h2>
        <p className="panel-copy">
          这个独立前端项目连接平台 API，并在同一套界面里统一协同 control、data、collection 和 admin 四个接口面。
        </p>
      </article>
      <article className="panel-card">
        <p className="panel-eyebrow">API 基础地址</p>
        <h2>平台端点已就绪</h2>
        <p className="endpoint">目标：{connectionProfile?.baseUrl}</p>
        <p className="panel-copy">前端会通过按接口面分流的 client 发起请求，并在门户壳子里持续展示当前端点。</p>
      </article>
      <article className="panel-card">
        <p className="panel-eyebrow">接口面</p>
        <ul className="status-list">
          <li>控制面 Token 已加载</li>
          <li>数据面 Token 已加载</li>
          <li>采集面 Token 已加载</li>
          <li>管理面 Token 已加载</li>
        </ul>
      </article>
    </section>
  );
}