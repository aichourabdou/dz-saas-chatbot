const form = document.getElementById("form");
const modelSelect = document.getElementById("model");
const input = document.getElementById("input");
const messages = document.getElementById("messages");
const typing = document.getElementById("typing");
const history = [];

function bubble(role, text) {
  const div = document.createElement("div");
  div.className = "bubble " + role;
  div.textContent = text;
  messages.appendChild(div);
  messages.scrollTop = messages.scrollHeight;
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();

  const text = input.value.trim();
  if (!text) return;

  bubble("user", text);
  input.value = "";
  typing.hidden = false;

  try {
    const response = await fetch("/", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        message: text,
        history: history,
        model: modelSelect.value
      })
    });

    if (!response.ok) throw new Error("request failed");
    const data = await response.json();

    bubble("assistant", data.reply);
    history.push({ role: "user", content: text });
    history.push({ role: "assistant", content: data.reply });
  } catch (error) {
    bubble("assistant", "حدث خطأ، حاول مرة أخرى.");
  } finally {
    typing.hidden = true;
  }
});
