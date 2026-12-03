/* Detailed Views — the heatmap data table. Each metric cell is shaded by
   severity (exact s-colors + letter grades from the product's v1 API). */

function DVCell({ col, value }) {
  let text = value, bg = null, fg = null;
  if (Array.isArray(value)) { text = value[0]; bg = value[1]; fg = value[2] || '#000'; }
  const cls = 'dv-cell ' + (col.align === 'r' ? 'rgt' : col.align === 'c' ? 'ctr' : '');
  if (col.grade) {
    return (
      <td className={cls}>
        <span className="dv-grade" style={{ background: bg, color: fg }}>{text}</span>
      </td>
    );
  }
  return <td className={cls} style={bg ? { background: bg, color: fg } : null}>{window.fmt(text)}</td>;
}

function DetailedViews() {
  const tabs = [
    { label: 'Users & Machines - User - Users', icon: 'pi pi-users', active: true },
    { label: 'Users & Machines - User - User,…', icon: 'pi pi-users' },
    { label: 'April Users', mi: 'history_edu' },
    { label: 'Browser - Domain', mi: 'table_view' },
  ];
  const [active, setActive] = React.useState(tabs[0].label);

  return (
    <React.Fragment>
      <div className="view-tabs">
        {tabs.map((t) => (
          <div key={t.label} className={'view-tab' + (active === t.label ? ' active' : '')} onClick={() => setActive(t.label)}>
            {t.mi ? <span className="material-icons">{t.mi}</span> : <i className={t.icon} />} {t.label}
          </div>
        ))}
      </div>
      <div className="controls">
        <div className="controls-left">
          <div className="daterange"><span>5/3/26 - 5/9/26</span><span className="dr-cal"><i className="pi pi-calendar" /></span></div>
          <button className="btn btn-outlined"><i className="pi pi-table" /> Columns</button>
          <button className="btn btn-outlined"><i className="pi pi-filter" /> Filter &amp; API Options</button>
          <button className="btn btn-outlined btn-icon"><i className="pi pi-refresh" /></button>
        </div>
        <div className="controls-right">
          <button className="btn btn-outlined btn-icon"><i className="pi pi-undo" /></button>
          <button className="btn btn-outlined btn-icon"><i className="pi pi-refresh" style={{ transform: 'scaleX(-1)' }} /></button>
          <button className="btn btn-outlined btn-icon"><i className="pi pi-sliders-h" /></button>
        </div>
      </div>

      <div className="dv-wrap">
        <div className="dv-scroll">
          <table className="dv-table">
            <thead>
              <tr>{window.DV_COLS.map((c) => (
                <th key={c.k} className={c.align === 'r' ? 'rgt' : c.align === 'c' ? 'ctr' : ''}>
                  {c.label} <i className="pi pi-sort-alt" />
                </th>
              ))}</tr>
            </thead>
            <tbody>
              {window.DV_ROWS.map((row, i) => (
                <tr key={i}>
                  {window.DV_COLS.map((c) => <DVCell key={c.k} col={c} value={row[c.k]} />)}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="dv-foot">
          <span className="lwl-muted">Last Updated: 3 weeks 3 days ago</span>
          <div className="dv-pager">
            <i className="pi pi-angle-double-left" /><i className="pi pi-angle-left" />
            <span className="dv-page">1</span>
            <i className="pi pi-angle-right" /><i className="pi pi-angle-double-right" />
            <span className="dv-pagesize">50 <i className="pi pi-chevron-down" /></span>
          </div>
        </div>
      </div>
    </React.Fragment>
  );
}

window.DetailedViews = DetailedViews;
