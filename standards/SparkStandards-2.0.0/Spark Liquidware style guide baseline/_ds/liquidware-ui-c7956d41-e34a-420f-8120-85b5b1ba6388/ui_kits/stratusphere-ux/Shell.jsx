/* Application header, side navigation, breadcrumbs — the app shell chrome.
   Mirrors application-header.html, application-side-navigation.ts, breadcrumbs. */

function AppHeader({ onToggleNav, navPinned, user, dark, onToggleDark, onLogout }) {
  const [focus, setFocus] = React.useState(false);
  const [q, setQ] = React.useState('');
  const [menu, setMenu] = React.useState(false);
  const initials = (user.user || 'JS').slice(0, 2).toUpperCase();

  return (
    <header className="hdr">
      <div className="hdr-left">
        <button className="hdr-iconbtn" title="Toggle Menu" onClick={onToggleNav}>
          <i className={'pi ' + (navPinned ? 'pi-window-minimize' : 'pi-window-maximize')} />
        </button>
        <a className="hdr-logo" title="Stratusphere UX Home page">
          <img src="../../assets/logo-primary-light.svg" alt="Stratusphere UX" />
        </a>
        <span className="hdr-ver">6.7.1-1</span>
      </div>

      <div className="hdr-search">
        <div className={'field' + (focus ? ' focus' : '')}>
          <i className="pi pi-search" />
          <input value={q} placeholder="Search" spellCheck="false"
            onFocus={() => setFocus(true)} onBlur={() => setFocus(false)}
            onChange={(e) => setQ(e.target.value)} />
          {q && <i className="pi pi-times" style={{ cursor: 'pointer' }} onClick={() => setQ('')} />}
        </div>
      </div>

      <div className="hdr-right">
        <button className="hdr-iconbtn" title="help"><i className="pi pi-question-circle" /></button>
        <div style={{ position: 'relative' }}>
          <span className="avatar" title={user.user} onClick={() => setMenu((m) => !m)}>{initials}</span>
          {menu && (
            <React.Fragment>
              <div style={{ position: 'fixed', inset: 0, zIndex: 40 }} onClick={() => setMenu(false)} />
              <div className="menu" style={{ right: 0, top: 38 }}>
                <div className="menu-item"><i className="pi pi-cog" /> Settings</div>
                <div className="menu-item" onClick={() => { onToggleDark(); setMenu(false); }}>
                  <i className={'pi ' + (dark ? 'pi-moon' : 'pi-sun')} /> Toggle Visual Mode
                </div>
                <div className="menu-item" onClick={onLogout}><i className="pi pi-sign-out" /> Logout</div>
              </div>
            </React.Fragment>
          )}
        </div>
      </div>
    </header>
  );
}

function NavIcon({ item }) {
  if (item.mi) return <span className="material-icons">{item.mi}</span>;
  return <i className={item.icon} />;
}

function SideNav({ active, onSelect, collapsed }) {
  return (
    <nav className={'nav' + (collapsed ? ' collapsed' : '')} aria-label="application navigation">
      {window.NAV.map((group, gi) => (
        <div className="nav-group" key={gi}>
          {group.label && <div className="nav-label">{group.label}</div>}
          {group.items.map((item) => (
            <div key={item.key}
              className={'nav-item' + (active === item.key ? ' active' : '') + (item.disabled ? ' disabled' : '')}
              onClick={() => !item.disabled && onSelect(item.key)}>
              <NavIcon item={item} />
              <span>{item.label}</span>
              {item.chev && <i className="pi pi-chevron-right chev" />}
            </div>
          ))}
        </div>
      ))}
    </nav>
  );
}

function CrumbIcon({ icon, mi }) {
  if (mi) return <span className="material-icons">{mi}</span>;
  if (icon) return <i className={icon} />;
  return null;
}

function Breadcrumbs({ trail }) {
  return (
    <nav className="crumbs" aria-label="Breadcrumb navigation">
      <a className="crumb-home"><i className="pi pi-home" /></a>
      {trail.map((t, i) => (
        <React.Fragment key={i}>
          <span className="sep"><i className="pi pi-angle-right" /></span>
          {i === trail.length - 1
            ? <span className="cur"><CrumbIcon icon={t.icon} mi={t.mi} /> {t.label}</span>
            : <a><CrumbIcon icon={t.icon} mi={t.mi} /> {t.label}</a>}
        </React.Fragment>
      ))}
    </nav>
  );
}

Object.assign(window, { AppHeader, SideNav, Breadcrumbs });
