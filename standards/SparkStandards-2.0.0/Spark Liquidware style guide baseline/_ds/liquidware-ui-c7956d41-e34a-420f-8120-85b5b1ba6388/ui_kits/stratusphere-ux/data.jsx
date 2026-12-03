/* Shared data for the Stratusphere UX kit — modeled on the real product
   (Overview/Summary, Individual Views, Detailed Views). */

const GFP = {
  good: { color: '#16a34a', chart: '#22c55e', label: 'Good' },
  fair: { color: '#ca8a04', chart: '#eab308', label: 'Fair' },
  poor: { color: '#dc2626', chart: '#ef4444', label: 'Poor' },
};
// chart greens/yellows/reds as used in the product donuts/bars
const C = { g: '#3cb44b', f: '#f0b400', p: '#e02b2b' };

const DOMAINS = ['CORP.acme.local', 'ENG.acme.local', 'Local Machine'];

// side navigation — mirrors application-side-navigation.ts
const NAV = [
  { items: [
    { key: 'recent', label: 'Recent', icon: 'pi pi-clock', chev: true },
    { key: 'starred', label: 'Starred', icon: 'pi pi-star', chev: true },
  ]},
  { label: 'Dashboards', items: [
    { key: 'overview', label: 'Overview', icon: 'pi pi-chart-line' },
    { key: 'custom', label: 'Custom Dashboards', icon: 'pi pi-objects-column' },
  ]},
  { label: 'Environment', items: [
    { key: 'individual', label: 'Individual Views', mi: 'devices' },
    { key: 'detailed', label: 'Detailed Views', mi: 'table_view' },
    { key: 'reports', label: 'Reports', mi: 'summarize' },
    { key: 'legacy-search', label: 'Legacy Search', mi: 'pageview' },
    { key: 'legacy-spot', label: 'Legacy Spot Checks', icon: 'pi pi-check-circle' },
    { key: 'legacy-inspector', label: 'Legacy Advanced Inspector', icon: 'pi pi-table' },
  ]},
  { label: 'Administration', items: [
    { key: 'status', label: 'Status', icon: 'pi pi-chart-bar' },
    { key: 'configuration', label: 'Configuration', icon: 'pi pi-cog', disabled: true },
    { key: 'inventory', label: 'Inventory', icon: 'pi pi-receipt' },
  ]},
];

// real Overview sub-tabs (overview-tab-list.ts)
const OVERVIEW_TABS = [
  { label: 'Summary', icon: 'pi pi-globe' },
  { label: 'Resources', icon: 'pi pi-database' },
  { label: 'Application Experience', icon: 'pi pi-microsoft' },
  { label: 'Login Experience', icon: 'pi pi-user' },
  { label: 'Asset Management', icon: 'pi pi-desktop' },
];

// Individual-view tabs (en.json overviewTabs)
const IV_TABS = ['Summary', 'CPU', 'RAM', 'Disk', 'Network', 'Applications & Processes',
  'Login & Logoff', 'Remote Session Display', 'Events & Alerts', 'Browser', 'Trending'];

// the two "observed" summary bars
const OBSERVED = [
  { id: 'machines', label: 'Machines Observed', icon: 'pi pi-desktop', amount: 16, total: 27 },
  { id: 'users', label: 'Users Observed', icon: 'pi pi-users', amount: 5, total: 95 },
];

// Overview/Summary widgets — kind: donut | bar | table | nodata
const OV_WIDGETS = [
  { id: 'mux', title: 'Machines by UX', icon: 'pi pi-desktop', link: true, kind: 'donut',
    center: { pct: '0%', label: 'Poor UX' },
    legend: [['Good UX', 11, C.g], ['Fair UX', 5, C.f], ['Poor UX', 0, C.p]],
    footer: [['Min', '2.19', C.f], ['Avg', '2.81', C.f], ['Peak Avg', '2.83', C.g]] },
  { id: 'uux', title: 'Users by UX', icon: 'pi pi-users', link: true, kind: 'donut',
    center: { pct: '0%', label: 'Poor UX' },
    legend: [['Good UX', 4, C.g], ['Fair UX', 1, C.f], ['Poor UX', 0, C.p]],
    footer: [['Min', '2.19', C.f], ['Avg', '2.75', C.f], ['Peak Avg', '2.8', C.g]] },
  { id: 'nsr', title: 'Machines by Network Security Risk', icon: 'pi pi-desktop', link: true, kind: 'bar',
    dropdown: 'VMware',
    bars: [['', 8, C.g], ['', 0, C.f], ['', 91, C.p]],
    legend: [['Low', 1, C.g], ['Medium', 0, C.f], ['High', 11, C.p]],
    footer: [['Avg', 'High', C.p], ['Peak', 'High', C.p]] },
  { id: 'wi', title: 'Workspace Impact', mi: 'work', link: true, kind: 'bar',
    bars: [['58%', 58, C.g], ['35%', 35, C.f], ['5%', 5, C.p]],
    legend: [['Low', 10, C.g], ['Medium', 6, C.f], ['High', 1, C.p]],
    footer: [['Avg', 'Low', C.g], ['Peak Avg', 'High', C.p], ['Peak', 'High', C.p]] },
  { id: 'mtux', title: 'Machine Types by UX', icon: 'pi pi-desktop', kind: 'bar',
    dropdown: 'VMware',
    bars: [['66%', 66, C.g], ['33%', 33, C.f], ['0%', 0, C.p]],
    legend: [['Good UX', 8, C.g], ['Fair UX', 4, C.f], ['Poor UX', 0, C.p]],
    footer: [['Min', '2.62', C.f], ['Avg', '2.81', C.f], ['Peak Avg', '2.84', C.g]] },
  { id: 'os', title: 'Operating Systems', icon: 'pi pi-microsoft', kind: 'donut',
    dropdown: 'Oracle Linux Server',
    center: { pct: '0%', label: 'Poor' },
    legend: [['Good', 4, C.g], ['Fair', 4, C.f], ['Poor', 0, C.p]],
    footer: [['Min', '2.62', C.f], ['Avg', '2.77', C.f], ['Peak Avg', '2.8', C.g]] },
  { id: 'upt', title: 'Machine Uptimes by Days', icon: 'pi pi-desktop', kind: 'donut',
    center: { pct: '25%', label: '> 28' }, mix: [9, 3, 4],
    legend: [['<= 14', 9, C.g], ['14 - 28', 3, C.f], ['> 28', 4, C.p]],
    footer: [['Avg', '38.8 days', C.p], ['Peak Avg', '40.1 days', C.p], ['Peak', '212.4 days', C.p]] },
  { id: 'ldu', title: 'Login Delay UX by User', icon: 'pi pi-users', kind: 'donut',
    center: { pct: '0%', label: '> 21s' }, mix: [1, 0, 0],
    legend: [['<= 12s', 1, C.g], ['12 - 21s', 0, C.f], ['> 21s', 0, C.p]],
    footer: [['Avg', '0.3 s', C.g], ['Peak Avg', '1 s', C.g], ['Peak', '1 s', C.g]] },
  { id: 'tuwr', title: 'Top 10 Users by Workload Ranking', icon: 'pi pi-users', kind: 'table',
    cols: ['USER', 'RANK'],
    rows: [['nalba', 1], ['friend', 2], ['DnyaneshKhare', 3], ['lwl', 4], ['thinos', 5]],
    page: '1 of 1' },
  { id: 'tmwr', title: 'Top 10 Machines by Workload Ranking', icon: 'pi pi-desktop', kind: 'table',
    cols: ['MACHINE', 'RANK'],
    rows: [['nalba-latitude', 1], ['vDKhare-WinXl-01', 2], ['ubuntu2004build-1.trustednetwork.biz', 3],
      ['devhub.trustednetwork.biz', 4], ['centos8build.trustednetwork.biz', 5]],
    page: '1 of 2' },
  { id: 'ldt', title: 'Login Delay UX by Type', icon: 'pi pi-users', kind: 'bar',
    bars: [['100%', 100, C.g]],
    legend: [['<= 12s', 1, C.g], ['12 - 21s', 0, C.f], ['> 21s', 0, C.p]],
    footer: [['Avg', '0.3 s', C.g], ['Peak Avg', '1 s', C.g], ['Peak', '1 s', C.g]] },
  { id: 'rslc', title: 'Remote Session Latency Counts', icon: 'pi pi-wifi', kind: 'nodata' },
];

// Individual Views — detail cards for one machine/user
const IV_CARDS = [
  { id: 'machine', title: 'Machine', icon: 'pi pi-desktop', big: 'desktop-c65gr6p',
    rows: [['Type', 'Physical'], ['Make', 'Dell Inc.'], ['Model', 'Latitude 5530'], ['Location', 'Alpharetta, Georgia US']] },
  { id: 'os', title: 'Operating System', icon: 'pi pi-microsoft', big: 'Windows 11',
    rows: [['Edition', 'Windows 11 Pro'], ['Version', '25H2'], ['Boot Time', 'Nov 13 2025, 10:55 am']] },
  { id: 'ux', title: 'User Experience', mi: 'insights', big: '81.6%', sub: 'UX Score: 2.45', chart: 'area-flat', link: false,
    rows: [['App Launch', '19.8s'], ['ANR Count', '0']] },
  { id: 'user', title: 'User Information', icon: 'pi pi-user', big: 'DnyaneshKhare',
    rows: [['UX Rating', 'Fair'], ['Last Seen', 'Nov 18 2025, 09:54 am'], ['Admin', 'No']] },
  { id: 'cpu', title: 'CPU Utilization', icon: 'pi pi-chart-line', link: true, big: '60%', sub: '12th Gen Intel® Core™ i7-1265U', chart: 'area-spiky',
    rows: [['Allocated', '18000 MHz'], ['Peak Avg', '16558.2 MHz, 92%']] },
  { id: 'ram', title: 'RAM Utilization', icon: 'pi pi-server', link: true, big: '50%', chart: 'area-rise',
    rows: [['Allocated', '63.69 GB'], ['Peak Avg', '32.1 GB, 50.4%']] },
  { id: 'disk', title: 'Disk Utilization', mi: 'disc_full', link: true, big: '99%', chart: 'bar-block',
    rows: [['Avg Latency', '0.07 ms']] },
  { id: 'net', title: 'Network Utilization', icon: 'pi pi-wifi', link: true, big: '310.5 KB/s', sub: 'Intel® Wi-Fi 6E AX211 160MHz, Realtek USB GbE Family Controller', chart: 'area-peak',
    rows: [['Link Speed', '912 MBit/s'], ['Peak Avg', '13767 KB/s']] },
  { id: 'gpu', title: 'GPU Utilization', icon: 'pi pi-desktop', empty: true },
  { id: 'npu', title: 'NPU Utilization', icon: 'pi pi-server', empty: true },
  { id: 'procload', title: 'Top Processes by Load Time', mi: 'format_list_bulleted', stub: 'table' },
  { id: 'procfg', title: 'Top Processes by User Foreground Focus', mi: 'format_list_bulleted', stub: 'table' },
];

// Detailed Views — heatmap data table (real columns + values + s-colors from tmp-data.ts)
const DV_COLS = [
  { k: 'user', label: 'User', align: 'r' },
  { k: 'ux', label: 'UX Score', align: 'c', grade: true },
  { k: 'login', label: 'Login Delay', align: 'r' },
  { k: 'load', label: 'App Load Time', align: 'r' },
  { k: 'anr', label: 'App Not Resp (ANR)', align: 'c' },
  { k: 'cpu', label: 'CPU Used %', align: 'r' },
  { k: 'queue', label: 'CPU Queue', align: 'r' },
  { k: 'ctx', label: 'Context Switching', align: 'r' },
  { k: 'mem', label: 'Memory Used %', align: 'r' },
  { k: 'page', label: 'Pagefile Used %', align: 'r' },
  { k: 'soft', label: 'Soft Page Faults', align: 'r' },
  { k: 'hard', label: 'Hard Page Faults', align: 'r' },
  { k: 'gdi', label: 'GDI Objects', align: 'r' },
  { k: 'gpu', label: 'GPU Core Used %', align: 'r' },
  { k: 'gmem', label: 'GPU Memory Used MB', align: 'r' },
];
// cell = value, or [value, bgColor, textColor]
const Y = '#FFFF99', O = '#FFCC66', R = '#ff6666';
const grade = (g, c) => [g, c, '#000'];
const DV_ROWS = [
  { user: 'zgu', ux: grade('B+', Y), login: 0, load: 1.4, anr: 0, cpu: 17.1, queue: ['11.17', R, '#fff'], ctx: 126175, mem: 77.8, page: 7.7, soft: ['20093', R, '#fff'], hard: ['3491', R, '#fff'], gdi: 82, gpu: 0.0, gmem: 1018 },
  { user: 'nalba', ux: grade('B+', Y), login: 1, load: ['3.9', Y], anr: 0, cpu: 12.6, queue: ['1.68', O], ctx: 15504, mem: ['83.4', Y], page: 9.1, soft: ['7534', Y], hard: ['1511', R, '#fff'], gdi: 56, gpu: 2.9, gmem: 1289 },
  { user: 'dnyaneshkhare', ux: grade('A-', '#01DF01'), login: 0, load: 0.0, anr: 0, cpu: 10.6, queue: ['1.52', O], ctx: 2822, mem: 66.4, page: ['12.4', Y], soft: 1214, hard: 74, gdi: 40, gpu: 0.0, gmem: 0 },
  { user: 'NO_LOGIN_USER', ux: grade('A-', '#01DF01'), login: 0, load: 0.0, anr: 0, cpu: 5.0, queue: ['1.49', O], ctx: 823, mem: 46.0, page: ['19.5', Y], soft: 848, hard: 21, gdi: 0, gpu: 0.0, gmem: 0 },
  { user: 'friend', ux: grade('A', '#15c015'), login: 0, load: ['2.2', Y], anr: 0, cpu: 8.7, queue: ['1.55', O], ctx: 435, mem: 48.4, page: 8.6, soft: 471, hard: 13, gdi: 0, gpu: ['38.3', Y], gmem: 252 },
  { user: 'thinos', ux: grade('A+', '#00d000'), login: 0, load: 0.0, anr: 0, cpu: 0.6, queue: ['1.06', O], ctx: 726, mem: 17.2, page: 0.0, soft: 0, hard: 0, gdi: 0, gpu: 0.0, gmem: 0 },
];

const fmt = (n) => typeof n === 'number' ? n.toLocaleString('en-US') : n;

Object.assign(window, { GFP, C, DOMAINS, NAV, OVERVIEW_TABS, IV_TABS, OBSERVED,
  OV_WIDGETS, IV_CARDS, DV_COLS, DV_ROWS, fmt });
