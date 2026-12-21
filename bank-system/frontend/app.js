const API_BASE = ""; // Frontend раздаётся тем же Go-сервером.
const state = {
  accountId: Number(localStorage.getItem("bank_account_id")) || null,
  userId: Number(localStorage.getItem("bank_user_id")) || null,
  userName: localStorage.getItem("bank_user_name") || "Гость",
  account: null,
  operation: "deposit"
};

const $ = (selector) => document.querySelector(selector);
const money = (value) => `${new Intl.NumberFormat("ru-RU").format(value ?? 0)} TJS`;

async function apiRequest(path, options = {}) {
  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: { "Content-Type": "application/json", ...(options.headers || {}) }
  });
  const raw = await response.text();
  let data = {};
  try { data = raw ? JSON.parse(raw) : {}; } catch { data = { error: raw || "Некорректный ответ сервера" }; }
  if (!response.ok) throw new Error(data.error || `Ошибка HTTP ${response.status}`);
  return data;
}

function showToast(message) {
  const toast = $("#toast");
  toast.textContent = message;
  toast.classList.add("show");
  clearTimeout(showToast.timer);
  showToast.timer = setTimeout(() => toast.classList.remove("show"), 3200);
}

function setBusy(button, busy, text = "Обработка...") {
  if (busy) { button.dataset.originalText = button.textContent; button.disabled = true; button.textContent = text; }
  else { button.disabled = false; button.textContent = button.dataset.originalText || button.textContent; }
}

function updateProfile() {
  $("#profileName").textContent = state.userName;
  $("#welcomeName").textContent = `${state.userName} 👋`;
  $("#avatarInitial").textContent = (state.userName.trim()[0] || "U").toUpperCase();
  $("#detailOwner").textContent = state.userName;
}

function switchView(name) {
  document.querySelectorAll(".view").forEach(view => view.classList.remove("active-view"));
  $(`#view-${name}`).classList.add("active-view");
  document.querySelectorAll(".nav-item").forEach(button => button.classList.toggle("active", button.dataset.view === name));
  const titles = { overview: "Обзор", activity: "Операции", account: "Мой счёт" };
  $("#pageTitle").textContent = titles[name] || "Обзор";
  $("#sidebar").classList.remove("open");
  if (name === "activity") loadTransactions();
}

function renderAccount() {
  const account = state.account;
  const balance = account ? money(account.balance) : money(0);
  $("#balanceValue").innerHTML = `${account ? new Intl.NumberFormat("ru-RU").format(account.balance) : "0"} <small>TJS</small>`;
  $("#accountBalance").textContent = balance;
  $("#accountLabel").textContent = account ? `ID счёта: ${account.id}` : "Счёт не выбран";
  $("#detailAccountId").textContent = account?.id ?? "—";
  $("#detailUserId").textContent = account?.user_id ?? state.userId ?? "—";
  $("#detailOwner").textContent = state.userName;
  updateProfile();
}

async function loadAccount(showError = false) {
  if (!state.accountId) { state.account = null; renderAccount(); renderTransactions([]); return; }
  try {
    state.account = await apiRequest(`/accounts/${state.accountId}`);
    localStorage.setItem("bank_account_id", state.accountId);
    renderAccount();
    await loadTransactions();
    $("#serverStatus").textContent = "Сервер подключён";
    $(".status-dot").style.background = "#55d6a2";
  } catch (error) {
    state.account = null; renderAccount();
    $("#serverStatus").textContent = "Нет подключения";
    $(".status-dot").style.background = "#ff8585";
    if (showError) showToast(error.message);
  }
}

function transactionPresentation(tx, accountId) {
  let type = tx.type || "operation", title = "Операция", icon = "↔", sign = "", className = "transfer";
  if (type === "deposit") { title = "Пополнение счёта"; icon = "↓"; sign = "+"; className = "deposit"; }
  else if (type === "withdraw") { title = "Снятие средств"; icon = "↑"; sign = "−"; className = "withdraw"; }
  else if (type === "transfer") {
    const incoming = tx.to_account === accountId;
    title = incoming ? `Перевод от счёта #${tx.from_account}` : `Перевод на счёт #${tx.to_account}`;
    icon = incoming ? "↓" : "↗"; sign = incoming ? "+" : "−"; className = "transfer";
  }
  const date = tx.created_at ? new Date(tx.created_at).toLocaleString("ru-RU", { day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" }) : "Дата не указана";
  const amount = `${sign}${money(tx.amount)}`;
  return { title, icon, date, amount, className, positive: sign === "+", type };
}

function renderTransactions(transactions) {
  const renderInto = (container, rows) => {
    container.replaceChildren();
    if (!rows.length) {
      const empty = document.createElement("div"); empty.className = "empty-state";
      empty.textContent = state.accountId ? "Операций пока нет." : "Сначала подключи или создай счёт.";
      container.appendChild(empty); return;
    }
    rows.forEach(tx => {
      const item = transactionPresentation(tx, state.accountId);
      const row = document.createElement("div"); row.className = "transaction-row";
      const title = document.createElement("div"); title.className = "transaction-title";
      const icon = document.createElement("span"); icon.className = `tx-icon ${item.className}`; icon.textContent = item.icon;
      const label = document.createElement("span"); label.textContent = item.title;
      title.append(icon, label);
      const date = document.createElement("span"); date.className = "transaction-date"; date.textContent = item.date;
      const type = document.createElement("span"); type.className = "transaction-type"; type.textContent = item.type;
      const amount = document.createElement("strong"); amount.className = `align-right ${item.positive ? "amount-positive" : "amount-negative"}`; amount.textContent = item.amount;
      row.append(title, date, type, amount); container.appendChild(row);
    });
  };
  renderInto($("#recentTransactions"), transactions.slice(-5).reverse());
  renderInto($("#allTransactions"), [...transactions].reverse());
}

async function loadTransactions() {
  if (!state.accountId) { renderTransactions([]); return; }
  try {
    const data = await apiRequest(`/transactions/${state.accountId}`);
    renderTransactions(Array.isArray(data) ? data : []);
  } catch (error) { showToast(`Не удалось загрузить операции: ${error.message}`); }
}

function openOperation(type) {
  if (!state.accountId || !state.account) { showToast("Сначала создай или подключи счёт."); switchView("account"); return; }
  state.operation = type;
  const config = {
    deposit: { title: "Пополнить счёт", desc: "Укажи сумму, которую нужно внести на счёт.", symbol: "↓", button: "Пополнить счёт" },
    withdraw: { title: "Снять средства", desc: "Укажи сумму для снятия со счёта.", symbol: "↑", button: "Снять средства" },
    transfer: { title: "Перевести деньги", desc: "Укажи счёт получателя и сумму перевода.", symbol: "⇄", button: "Перевести деньги" }
  }[type];
  $("#modalTitle").textContent = config.title;
  $("#modalDescription").textContent = config.desc;
  $("#modalSymbol").textContent = config.symbol;
  $("#submitOperation").textContent = config.button;
  $("#recipientField").classList.toggle("hidden", type !== "transfer");
  $("#operationAmount").value = ""; $("#recipientId").value = ""; $("#modalError").textContent = "";
  $("#operationModal").classList.add("open"); $("#operationModal").setAttribute("aria-hidden", "false");
  $("#operationAmount").focus();
}

function closeModal() { $("#operationModal").classList.remove("open"); $("#operationModal").setAttribute("aria-hidden", "true"); }

async function submitOperation(event) {
  event.preventDefault();
  const amount = Number($("#operationAmount").value);
  const recipient = Number($("#recipientId").value);
  const errorBox = $("#modalError");
  errorBox.textContent = "";
  if (!Number.isSafeInteger(amount) || amount <= 0) { errorBox.textContent = "Введи положительную сумму целым числом."; return; }
  if (state.operation === "transfer" && (!Number.isInteger(recipient) || recipient <= 0 || recipient === state.accountId)) { errorBox.textContent = "Укажи корректный ID другого счёта."; return; }
  const button = $("#submitOperation"); setBusy(button, true);
  try {
    let result;
    if (state.operation === "deposit") result = await apiRequest(`/accounts/${state.accountId}/deposit`, { method: "POST", body: JSON.stringify({ amount }) });
    if (state.operation === "withdraw") result = await apiRequest(`/accounts/${state.accountId}/withdraw`, { method: "POST", body: JSON.stringify({ amount }) });
    if (state.operation === "transfer") result = await apiRequest("/transfers", { method: "POST", body: JSON.stringify({ from_account: state.accountId, to_account: recipient, amount }) });
    closeModal(); showToast(result.message || "Операция успешно выполнена."); await loadAccount();
  } catch (error) { errorBox.textContent = error.message; }
  finally { setBusy(button, false); }
}

async function createUserAndAccount(event) {
  event.preventDefault();
  const name = $("#newUserName").value.trim();
  if (!name) return;
  const button = event.submitter; setBusy(button, true, "Создаём...");
  try {
    const user = await apiRequest("/users", { method: "POST", body: JSON.stringify({ name }) });
    const account = await apiRequest("/accounts", { method: "POST", body: JSON.stringify({ user_id: user.id }) });
    state.userId = user.id; state.accountId = account.id; state.userName = user.name;
    localStorage.setItem("bank_user_id", user.id); localStorage.setItem("bank_account_id", account.id); localStorage.setItem("bank_user_name", user.name);
    await loadAccount(); showToast(`Счёт #${account.id} успешно создан.`); switchView("overview");
  } catch (error) { showToast(error.message); }
  finally { setBusy(button, false); }
}

async function connectExistingAccount(event) {
  event.preventDefault();
  const id = Number($("#existingAccountId").value);
  if (!Number.isInteger(id) || id <= 0) return;
  const previous = state.accountId; state.accountId = id;
  try {
    const account = await apiRequest(`/accounts/${id}`);
    state.account = account; state.userId = account.user_id;
    localStorage.setItem("bank_account_id", id); localStorage.setItem("bank_user_id", account.user_id);
    if (!state.userName || state.userName === "Гость") state.userName = `Пользователь #${account.user_id}`;
    localStorage.setItem("bank_user_name", state.userName);
    renderAccount(); await loadTransactions(); showToast(`Счёт #${id} подключён.`); switchView("overview");
  } catch (error) { state.accountId = previous; showToast(error.message); }
}

async function checkServer() {
  try { await apiRequest("/accounts/0"); }
  catch (error) {
    // Ответ 400 на невалидный ID означает, что сервер доступен; сетевой отказ — нет.
    const online = !String(error.message).toLowerCase().includes("failed to fetch") && !String(error.message).toLowerCase().includes("networkerror");
    $("#serverStatus").textContent = online ? "Сервер доступен" : "Нет подключения";
    $(".status-dot").style.background = online ? "#55d6a2" : "#ff8585";
  }
}

document.querySelectorAll("[data-view]").forEach(button => button.addEventListener("click", () => switchView(button.dataset.view)));
document.querySelectorAll("[data-operation]").forEach(button => button.addEventListener("click", () => openOperation(button.dataset.operation)));
$("#operationForm").addEventListener("submit", submitOperation);
$("#closeModal").addEventListener("click", closeModal);
$("#operationModal").addEventListener("click", event => { if (event.target === $("#operationModal")) closeModal(); });
$("#createUserForm").addEventListener("submit", createUserAndAccount);
$("#connectAccountForm").addEventListener("submit", connectExistingAccount);
$("#refreshBtn").addEventListener("click", () => loadAccount(true));
$("#activityRefresh").addEventListener("click", loadTransactions);
$("#mobileMenu").addEventListener("click", () => $("#sidebar").classList.toggle("open"));
document.addEventListener("keydown", event => { if (event.key === "Escape") closeModal(); });

$("#todayDate").textContent = new Date().toLocaleDateString("ru-RU", { day: "numeric", month: "long", year: "numeric" });
updateProfile(); checkServer(); loadAccount();
