// Демонстрационные данные. Позже их можно заменить ответами Go API.
const chats = [
  { id: 1, name: "Марат", username: "@marat", avatar: "М", color: "green", time: "16:42", preview: "Отлично, тогда договорились", unread: 2, online: true,
    messages: [
      { text: "Привет! Как продвигается проект?", time: "16:35", mine: false },
      { text: "Уже почти закончил интерфейс. Осталось подключить API.", time: "16:38", mine: true },
      { text: "Отлично, тогда договорились", time: "16:42", mine: false }
    ] },
  { id: 2, name: "Дилшод", username: "@dilshod", avatar: "Д", color: "blue", time: "15:20", preview: "Скинь, пожалуйста, ссылку", unread: 0, online: true,
    messages: [{ text: "Скинь, пожалуйста, ссылку на макет", time: "15:20", mine: false }] },
  { id: 3, name: "Команда", username: "@team", avatar: "К", color: "pink", time: "Вчера", preview: "Азам: всем спасибо за работу", unread: 0, online: false,
    messages: [{ text: "Всем спасибо за работу!", time: "18:12", mine: true }] },
  { id: 4, name: "Фарид", username: "@farid", avatar: "Ф", color: "orange", time: "Пн", preview: "Да, я буду на месте", unread: 0, online: false,
    messages: [{ text: "Да, я буду на месте", time: "11:04", mine: false }] }
];

let activeChatId = 1;
const chatList = document.querySelector("#chatList");
const messagesEl = document.querySelector("#messages");
const searchInput = document.querySelector("#searchInput");

function renderChats(filter = "") {
  const filtered = chats.filter(chat => chat.name.toLowerCase().includes(filter.toLowerCase()));
  document.querySelector("#chatCount").textContent = filtered.length;
  chatList.innerHTML = "";
  filtered.forEach(chat => {
    const button = document.createElement("button");
    button.className = `chat-item ${chat.id === activeChatId ? "active" : ""}`;
    button.innerHTML = `
      <div class="avatar ${chat.color}">${chat.avatar}</div>
      <div class="chat-meta">
        <div class="chat-topline"><strong>${chat.name}</strong><span class="chat-time">${chat.time}</span></div>
        <span class="chat-preview">${escapeHtml(chat.preview)}</span>
      </div>
      ${chat.unread ? `<span class="unread">${chat.unread}</span>` : ""}
    `;
    button.addEventListener("click", () => {
      activeChatId = chat.id;
      chat.unread = 0;
      renderChats(searchInput.value);
      renderConversation();
    });
    chatList.appendChild(button);
  });
}

function renderConversation() {
  const chat = chats.find(item => item.id === activeChatId);
  if (!chat) return;
  document.querySelector("#headerAvatar").textContent = chat.avatar;
  document.querySelector("#headerAvatar").className = `avatar ${chat.color}`;
  document.querySelector("#headerName").textContent = chat.name;
  document.querySelector("#headerStatus").innerHTML = chat.online
    ? '<i class="online-dot"></i> в сети' : "был(а) недавно";
  document.querySelector("#detailsAvatar").textContent = chat.avatar;
  document.querySelector("#detailsAvatar").className = `avatar avatar-large ${chat.color}`;
  document.querySelector("#detailsName").textContent = chat.name;
  document.querySelector("#detailsUsername").textContent = chat.username;

  messagesEl.innerHTML = '<div class="day-divider">Сегодня</div>';
  chat.messages.forEach(message => {
    const row = document.createElement("div");
    row.className = `message-row ${message.mine ? "mine" : ""}`;
    row.innerHTML = `
      ${message.mine ? "" : `<div class="avatar message-avatar ${chat.color}">${chat.avatar}</div>`}
      <div class="bubble">${escapeHtml(message.text)}<span class="message-time">${message.time}</span></div>
    `;
    messagesEl.appendChild(row);
  });
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, char => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;"
  })[char]);
}

document.querySelector("#messageForm").addEventListener("submit", event => {
  event.preventDefault();
  const input = document.querySelector("#messageInput");
  const text = input.value.trim();
  if (!text) return;
  const chat = chats.find(item => item.id === activeChatId);
  const now = new Date().toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit" });
  chat.messages.push({ text, time: now, mine: true });
  chat.preview = text;
  chat.time = now;
  input.value = "";
  renderChats(searchInput.value);
  renderConversation();
});

searchInput.addEventListener("input", () => renderChats(searchInput.value));
document.querySelector("#newChatButton").addEventListener("click", () => {
  alert("Создание нового чата подключим к вашему Go API.");
});
document.querySelector("#closeDetails").addEventListener("click", () => {
  document.querySelector("#detailsPanel").style.display = "none";
});

renderChats();
renderConversation();

// Интеграция с Go:
// 1) REST: fetch("http://localhost:8080/api/chats") — получить список чатов.
// 2) WebSocket: new WebSocket("ws://localhost:8080/ws") — сообщения в реальном времени.
// 3) При отправке сообщения отправлять JSON на ваш endpoint, а не только добавлять его в массив.
// Адреса и формат JSON нужно согласовать с существующим backend.
