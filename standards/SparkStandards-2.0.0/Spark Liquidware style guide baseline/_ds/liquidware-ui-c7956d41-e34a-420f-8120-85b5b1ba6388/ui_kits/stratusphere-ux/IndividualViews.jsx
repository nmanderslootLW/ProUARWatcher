/* Individual Views — per-machine/user detail dashboard with view tabs,
   filter controls, and a grid of metric cards (some with area sparklines). */

function Sparkline({ kind }) {
  // simple inline SVG area chart; shapes vary by kind
  const shapes = {
    'area-flat': '0,30 12,26 24,28 36,24 48,25 60,22 72,23 84,20 96,18 108,8 120,6',
    'area-spiky': '0,34 12,30 24,18 36,24 48,12 60,20 72,10 84,22 96,16 108,26 120,30',
    'area-rise': '0,32 12,31 24,30 36,28 48,29 60,26 72,24 84,22 96,20 108,16 120,12',
    'area-peak': '0,34 12,33 24,32 36,30 48,22 60,6 72,18 84,28 96,24 108,30 120,33',
  };
  if (kind === 'bar-block') {
    return (
      <svg className="spark" viewBox="0 0 120 40" preserveAspectRatio="none">
        <rect x="40" y="2" width="60" height="38" className="spark-fill" />
      </svg>
    );
  }
  const pts = shapes[kind] || shapes['area-flat'];
  return (
    <svg className="spark" viewBox="0 0 120 40" preserveAspectRatio="none">
      <polygon className="spark-fill" points={`0,40 ${pts} 120,40`} />
      <polyline className="spark-line" points={pts} fill="none" />
    </svg>
  );
}

function IVCardIcon({ c }) {
  if (c.mi) return <span className="material-icons">{c.mi}</span>;
  return <i className={c.icon} />;
}

function IVCard({ c }) {
  return (
    <div className="card iv-card">
      <div className="iv-head">
        <span className={'iv-title' + (c.link ? ' link' : '')}><IVCardIcon c={c} /> {c.title}</span>
        {(c.link || c.chart) && <i className="pi pi-ellipsis-h ov-more" />}
      </div>
      {c.empty ? (
        <div className="iv-empty" />
      ) : c.stub ? (
        <div className="iv-stub lwl-muted">{c.stub}</div>
      ) : (
        <React.Fragment>
          {c.big && <div className="iv-big">{c.big}{c.id !== 'machine' && c.id !== 'os' && c.id !== 'user' && <span className="iv-unit"></span>}</div>}
          {c.sub && <div className="iv-sub">{c.sub}</div>}
          {c.chart && <Sparkline kind={c.chart} />}
          <div className="iv-rows">
            {c.rows && c.rows.map(([k, v], i) => (
              <div key={i} className="iv-row"><span className="iv-k">{k}:</span> <b>{v}</b></div>
            ))}
          </div>
        </React.Fragment>
      )}
    </div>
  );
}

function IndividualViews() {
  const [tab, setTab] = React.useState('Summary');
  const [viewTab, setViewTab] = React.useState('HAL-9000 / John Doe');
  const viewTabs = ['HAL-9000 / John Doe', 'Skynet'];

  return (
    <React.Fragment>
      <div className="view-tabs">
        {viewTabs.map((v) => (
          <div key={v} className={'view-tab' + (viewTab === v ? ' active' : '')} onClick={() => setViewTab(v)}>
            <span className="material-icons">grid_view</span> {v}
          </div>
        ))}
        <div className="view-tab newtab"><i className="pi pi-plus" /> New Tab</div>
      </div>
      <div className="controls">
        <div className="controls-left">
          <div className="daterange"><span>6/4/26</span><span className="dr-cal"><i className="pi pi-calendar" /></span></div>
          <button className="btn btn-primary"><i className="pi pi-filter" /> Filters <span className="badge-count">1</span></button>
          <button className="btn btn-text-link">Clear filters</button>
          <button className="btn btn-outlined btn-icon"><i className="pi pi-refresh" /></button>
        </div>
        <div className="controls-right">
          <button className="btn btn-outlined btn-icon"><i className="pi pi-sliders-h" /></button>
        </div>
      </div>
      <div className="tabbar">
        {window.IV_TABS.map((t) => (
          <div key={t} className={'tab' + (tab === t ? ' active' : '')} onClick={() => setTab(t)}>{t}</div>
        ))}
      </div>
      {tab === 'Summary' ? (
        <div className="ov-scroll">
          <div className="iv-grid">
            {window.IV_CARDS.map((c) => <IVCard key={c.id} c={c} />)}
          </div>
        </div>
      ) : (
        <div className="stub"><i className="pi pi-chart-line" /><h2>{tab}</h2>
          <p>The {tab} tab drills into {tab.toLowerCase()} metrics for this machine. Select <b>Summary</b> for the populated view.</p></div>
      )}
    </React.Fragment>
  );
}

window.IndividualViews = IndividualViews;
