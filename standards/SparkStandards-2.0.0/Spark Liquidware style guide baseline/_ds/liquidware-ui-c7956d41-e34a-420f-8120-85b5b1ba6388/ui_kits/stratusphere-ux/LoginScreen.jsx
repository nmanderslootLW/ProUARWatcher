/* Login screen — recreation of login-page.html.
   Frost form panel over the primary-950 + hex background. */
function LoginScreen({ onLogin }) {
  const [domain, setDomain] = React.useState(window.DOMAINS[0]);
  const [user, setUser] = React.useState('');
  const [pass, setPass] = React.useState('');
  const [show, setShow] = React.useState(false);
  const [remember, setRemember] = React.useState(true);
  const [busy, setBusy] = React.useState(false);
  const valid = user.trim() && pass.trim();

  const submit = (e) => {
    e.preventDefault();
    if (!valid) return;
    setBusy(true);
    setTimeout(() => onLogin({ user: user.trim() }), 850);
  };

  return (
    <main className="login">
      <form className="login-form" onSubmit={submit}>
        <div className="login-logo">
          <img src="../../assets/logo-primary-light.svg" alt="Liquidware Labs, Inc." />
        </div>

        <label className="login-select">
          <select value={domain} onChange={(e) => setDomain(e.target.value)}>
            {window.DOMAINS.map((d) => <option key={d} value={d}>{d}</option>)}
          </select>
          <i className="pi pi-chevron-down" />
        </label>

        <div className="login-field">
          <i className="pi pi-user lead" />
          <input type="text" placeholder="Username" value={user}
            autoComplete="off" onChange={(e) => setUser(e.target.value)} />
        </div>

        <div className="login-field">
          <i className="pi pi-lock lead" />
          <input type={show ? 'text' : 'password'} placeholder="Password" value={pass}
            autoComplete="off" onChange={(e) => setPass(e.target.value)} />
          <i className={'pi trail ' + (show ? 'pi-eye-slash' : 'pi-eye')}
            title="Toggle Visibility" onClick={() => setShow((s) => !s)} />
        </div>

        <label className="login-remember">
          <span className={'cb ' + (remember ? 'on' : '')} onClick={() => setRemember((r) => !r)}>
            {remember && <i className="pi pi-check" />}
          </span>
          Remember me
        </label>

        <div className="login-actions">
          <button type="button" className="btn btn-outlined login-license">License info</button>
          <button type="submit" className="btn btn-primary" disabled={!valid || busy}>
            {busy && <i className="pi pi-spin pi-spinner" />}
            <span>Sign In</span>
          </button>
        </div>
      </form>
      <p className="login-copy">Copyright © 2010-{new Date().getFullYear()} Liquidware Labs, Inc</p>
    </main>
  );
}
window.LoginScreen = LoginScreen;
