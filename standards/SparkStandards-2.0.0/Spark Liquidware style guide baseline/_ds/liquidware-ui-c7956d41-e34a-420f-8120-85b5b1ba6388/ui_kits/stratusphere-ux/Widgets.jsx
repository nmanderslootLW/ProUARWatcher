/* Overview dashboard widgets — modeled on the real product. */

function WIcon({ w }) {
  if (w.mi) return <span className="material-icons">{w.mi}</span>;
  return <i className={w.icon} />;
}

function ObservedBar({ tile }) {
  return (
    <div className="card observed">
      <span className="observed-label"><i className={tile.icon} /> {tile.label}</span>
      <span className="observed-val">{window.fmt(tile.amount)}<span className="sep">/{window.fmt(tile.total)}</span></span>
    </div>
  );
}

function Dropdown({ label }) {
  return <span className="ov-dd">{label}<i className="pi pi-chevron-down" /></span>;
}

function WidgetShell({ w, children }) {
  return (
    <div className="card ov-widget">
      <div className="ov-head">
        <span className={'ov-title' + (w.link ? ' link' : '')}>
          <WIcon w={w} /> <span className="ov-title-text">{w.title}</span>
        </span>
        <i className="pi pi-ellipsis-h ov-more" title="more" />
      </div>
      <div className="ov-body">{children}</div>
    </div>
  );
}

function Footer({ footer }) {
  if (!footer) return null;
  return (
    <div className="ov-footer">
      {footer.map(([label, val, color], i) => (
        <span key={i} className="ov-foot"><span className="ov-foot-l">{label}:</span> <b style={{ color }}>{val}</b></span>
      ))}
    </div>
  );
}

function Legend({ legend, active, setActive }) {
  return (
    <div className="ov-legend">
      {legend.map(([label, val, color], i) => (
        <div key={i} className={'ov-legrow' + (active === i ? ' on' : '')}
          onMouseEnter={() => setActive && setActive(i)} onMouseLeave={() => setActive && setActive(null)}>
          <span className="ov-leglabel" style={{ color }}>{label}</span>
          <span className="ov-legval" style={{ color }}>{val}</span>
        </div>
      ))}
    </div>
  );
}

function DonutWidget({ w }) {
  const [active, setActive] = React.useState(null);
  const vals = (w.mix || w.legend.map((l) => l[1]));
  const total = vals.reduce((a, b) => a + b, 0) || 1;
  let acc = 0;
  const stops = w.legend.map((l, i) => {
    const c = l[2];
    const start = (acc / total) * 100; acc += vals[i]; const end = (acc / total) * 100;
    const dim = active != null && active !== i;
    return `${dim ? '#d4d4d8' : c} ${start}% ${end}%`;
  }).join(', ');
  // when everything is 0 show a full grey ring
  const ring = total === 0 ? '#d4d4d8 0 100%' : stops;
  return (
    <WidgetShell w={w}>
      <div className="ov-donut-body">
        <div className="ov-donut">
          <div className="ov-donut-ring" style={{ background: `conic-gradient(${ring})` }} />
          <div className="ov-donut-hole">
            <span className="ov-donut-pct">{w.center.pct}</span>
            <span className="ov-donut-cap">{w.center.label}</span>
          </div>
        </div>
        <RightCol w={w}>
          <Legend legend={w.legend} active={active} setActive={setActive} />
        </RightCol>
      </div>
      <Footer footer={w.footer} />
    </WidgetShell>
  );
}

function RightCol({ w, children }) {
  return (
    <div className="ov-rightcol">
      {w.dropdown && <Dropdown label={w.dropdown} />}
      {children}
    </div>
  );
}

function BarWidget({ w }) {
  const max = Math.max(...w.bars.map((b) => b[1]), 100);
  return (
    <WidgetShell w={w}>
      <div className="ov-bar-body">
        <div className="ov-bars">
          {w.bars.map(([cap, v, color], i) => (
            <div key={i} className="ov-bar-col">
              <div className="ov-bar-track">
                <div className="ov-bar-fill" style={{ height: `${(v / max) * 100}%`, background: color }}>
                  {cap && <span className="ov-bar-cap">{cap}</span>}
                </div>
              </div>
            </div>
          ))}
        </div>
        <RightCol w={w}>
          <Legend legend={w.legend} />
        </RightCol>
      </div>
      <Footer footer={w.footer} />
    </WidgetShell>
  );
}

function TableWidget({ w }) {
  return (
    <WidgetShell w={w}>
      <table className="ov-table">
        <thead><tr>{w.cols.map((c, i) => (
          <th key={i} className={i === 0 ? '' : 'rgt'}>{c} <i className="pi pi-sort-alt" /></th>
        ))}</tr></thead>
        <tbody>
          {w.rows.map((r, i) => (
            <tr key={i}><td>{r[0]}</td><td className="rgt">{r[1]}</td></tr>
          ))}
        </tbody>
      </table>
      <div className="ov-pager">{w.page} <i className="pi pi-chevron-left" /> <i className="pi pi-chevron-right" /></div>
    </WidgetShell>
  );
}

function NoDataWidget({ w }) {
  return (
    <WidgetShell w={w}>
      <div className="ov-nodata">No data available</div>
    </WidgetShell>
  );
}

function OverviewWidget({ w }) {
  if (w.kind === 'donut') return <DonutWidget w={w} />;
  if (w.kind === 'bar') return <BarWidget w={w} />;
  if (w.kind === 'table') return <TableWidget w={w} />;
  return <NoDataWidget w={w} />;
}

function OverviewControls({ onRefresh }) {
  return (
    <div className="controls">
      <div className="controls-left">
        <div className="daterange">
          <span>5/31/26 - 6/6/26</span>
          <span className="dr-cal"><i className="pi pi-calendar" /></span>
        </div>
        <button className="btn btn-outlined"><i className="pi pi-sort-alt" /> Sort</button>
        <button className="btn btn-outlined"><i className="pi pi-filter" /> Filters</button>
        <button className="btn btn-outlined btn-icon" title="Updated: 2 min ago" onClick={onRefresh}><i className="pi pi-refresh" /></button>
      </div>
      <div className="controls-right">
        <button className="btn btn-outlined btn-icon" title="Settings"><i className="pi pi-sliders-h" /></button>
      </div>
    </div>
  );
}

Object.assign(window, { ObservedBar, OverviewWidget, OverviewControls });
