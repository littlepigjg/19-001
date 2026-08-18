const API = '/api/v1';

const STATUS_TEXT = {
  pending: '待发运',
  in_transit: '运输中',
  arrived: '已到达',
  cancelled: '已取消',
  open: '未处理',
  acknowledged: '已确认',
  resolved: '已解决',
  critical: '严重',
  warning: '警告',
  high_temp: '高温越界',
  low_temp: '低温越界',
};

function fmtTime(s) {
  if (!s) return '-';
  const d = new Date(s);
  return isNaN(d) ? s : d.toLocaleString('zh-CN');
}

async function api(path, options = {}) {
  const resp = await fetch(API + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!resp.ok) throw new Error((await resp.json()).message || resp.statusText);
  return resp.json();
}

async function checkStatus() {
  const el = document.getElementById('server-status');
  try {
    const resp = await fetch('/health');
    if (resp.ok) {
      el.textContent = '服务正常';
      el.classList.add('ok');
      el.classList.remove('err');
    } else {
      throw new Error('unhealthy');
    }
  } catch (e) {
    el.textContent = '服务异常';
    el.classList.add('err');
    el.classList.remove('ok');
  }
}

async function loadStats() {
  const [orders, alarms] = await Promise.all([
    api('/stats/orders'),
    api('/stats/alarms'),
  ]);
  const data = orders.data;
  const alarmData = alarms.data;
  document.getElementById('stat-cards').innerHTML = [
    ['运输单总数', data.total],
    ['运输中', data.in_transit],
    ['已到达', data.arrived],
    ['未处理告警', alarmData.open],
    ['严重告警', alarmData.critical],
  ].map(([label, value]) => `<div class="card"><div class="label">${label}</div><div class="value">${value}</div></div>`).join('');
}

async function loadOrders() {
  const resp = await api('/orders?size=50');
  const tbody = document.querySelector('#orders-table tbody');
  tbody.innerHTML = resp.data.items.map(o => `
    <tr>
      <td>${o.order_no}</td>
      <td>${o.goods_name || '-'}</td>
      <td>${o.goods_type || '-'}</td>
      <td><span class="badge ${o.status}">${STATUS_TEXT[o.status] || o.status}</span></td>
      <td>${fmtTime(o.planned_departure)}</td>
      <td><button data-order="${o.id}" data-no="${o.order_no}" class="btn-record">上报温度</button></td>
    </tr>
  `).join('');

  tbody.querySelectorAll('.btn-record').forEach(btn => {
    btn.addEventListener('click', () => recordTemperature(btn.dataset.order));
  });
}

async function loadAlarms() {
  const resp = await api('/alarms?size=50');
  const tbody = document.querySelector('#alarms-table tbody');
  tbody.innerHTML = resp.data.items.map(a => `
    <tr>
      <td>${STATUS_TEXT[a.type] || a.type}</td>
      <td><span class="badge ${a.severity}">${STATUS_TEXT[a.severity] || a.severity}</span></td>
      <td>${a.actual_value}℃</td>
      <td><span class="badge ${a.status}">${STATUS_TEXT[a.status] || a.status}</span></td>
      <td>${fmtTime(a.created_at)}</td>
      <td>${a.status === 'open' ? `<button data-alarm="${a.id}" class="btn-ack">确认</button>` : '-'}</td>
    </tr>
  `).join('');

  tbody.querySelectorAll('.btn-ack').forEach(btn => {
    btn.addEventListener('click', async () => {
      await api(`/alarms/${btn.dataset.alarm}/ack`, { method: 'PATCH', body: JSON.stringify({ by: 'admin' }) });
      await loadAlarms();
      await loadStats();
    });
  });
}

async function recordTemperature(orderId) {
  const temp = prompt('请输入当前温度（℃）：', '5');
  if (temp === null) return;
  const body = {
    order_id: orderId,
    sensor_id: 'sen_0001',
    temperature: parseFloat(temp),
    humidity: 60,
    recorded_at: new Date().toISOString(),
  };
  try {
    await api('/temperature-records', { method: 'POST', body: JSON.stringify(body) });
    await Promise.all([loadOrders(), loadAlarms(), loadStats()]);
  } catch (e) {
    alert('上报失败：' + e.message);
  }
}

const orderDialog = document.getElementById('order-dialog');
document.getElementById('btn-new-order').addEventListener('click', () => orderDialog.showModal());
document.getElementById('btn-cancel-order').addEventListener('click', () => orderDialog.close());

document.getElementById('order-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const form = new FormData(e.target);
  const payload = {
    order_no: form.get('order_no'),
    route_id: form.get('route_id'),
    vehicle_id: form.get('vehicle_id'),
    sensor_id: form.get('sensor_id'),
    driver_name: form.get('driver_name'),
    goods_name: form.get('goods_name'),
    goods_type: form.get('goods_type'),
  };
  try {
    await api('/orders', { method: 'POST', body: JSON.stringify(payload) });
    orderDialog.close();
    await loadOrders();
    await loadStats();
  } catch (err) {
    alert('创建失败：' + err.message);
  }
});

document.getElementById('btn-refresh-orders').addEventListener('click', loadOrders);
document.getElementById('btn-refresh-alarms').addEventListener('click', loadAlarms);

async function boot() {
  await checkStatus();
  await Promise.all([loadStats(), loadOrders(), loadAlarms()]);
}

boot();
