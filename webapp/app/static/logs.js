"use strict";

// Standalone logs window. Subscribes to the same /events SSE stream as the main
// page but renders only the producer/consumer log panes.
const logConsumer = document.getElementById("log-consumer");
const logProducer = document.getElementById("log-producer");

// Newest line on top: reverse the oldest→newest log blob for display.
function newestFirst(text) {
  return text.replace(/\n+$/, "").split("\n").reverse().join("\n");
}

function renderLogs(logs) {
  if (!logs) return;
  if (logs.consumer != null) logConsumer.textContent = newestFirst(logs.consumer);
  if (logs.producer != null) logProducer.textContent = newestFirst(logs.producer);
}

function connect() {
  const es = new EventSource("/events");
  es.addEventListener("status", (e) => renderLogs(JSON.parse(e.data).logs));
  es.addEventListener("tables", (e) => renderLogs(JSON.parse(e.data).logs));
  es.onerror = () => {
    es.close();
    setTimeout(connect, 1500);
  };
}

connect();
