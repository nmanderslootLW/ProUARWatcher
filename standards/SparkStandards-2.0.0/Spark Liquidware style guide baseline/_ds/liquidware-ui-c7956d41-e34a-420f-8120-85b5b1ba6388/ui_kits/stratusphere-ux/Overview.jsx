/* Overview dashboard page + a generic stub for not-yet-built screens. */

function Overview() {
  const [tab, setTab] = React.useState('Summary');
  const [tick, setTick] = React.useState(0);

  return (
    <React.Fragment>
      <div className="tabbar">
        {window.OVERVIEW_TABS.map((t) => (
          <div key={t.label} className={'tab' + (tab === t.label ? ' active' : '')} onClick={() => setTab(t.label)}>
            <i className={t.icon} /> {t.label}
          </div>
        ))}
      </div>
      <OverviewControls onRefresh={() => setTick((t) => t + 1)} />
      {tab === 'Summary' ? (
        <div className="ov-scroll" key={tick}>
          <div className="ov-observed">
            {window.OBSERVED.map((t) => <ObservedBar key={t.id} tile={t} />)}
          </div>
          <div className="ov-grid">
            {window.OV_WIDGETS.map((w) => <OverviewWidget key={w.id} w={w} />)}
          </div>
        </div>
      ) : (
        <div className="stub">
          <i className="pi pi-chart-bar" />
          <h2>{tab}</h2>
          <p>This Overview tab follows the same card grid and Good / Fair / Poor language shown on <b>Summary</b>. Select <b>Summary</b> to see the populated dashboard.</p>
        </div>
      )}
    </React.Fragment>
  );
}

function Stub({ title, icon, mi }) {
  return (
    <div className="stub">
      {mi ? <span className="material-icons" style={{ fontSize: 44 }}>{mi}</span> : <i className={icon || 'pi pi-compass'} />}
      <h2>{title}</h2>
      <p>Part of the Stratusphere UX console. This UI kit fully builds out <b>Overview</b>, <b>Individual Views</b>, and <b>Detailed Views</b>; other areas share the same shell, controls, and GFP language.</p>
    </div>
  );
}

Object.assign(window, { Overview, Stub });
