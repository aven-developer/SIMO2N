import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App.jsx";
import "./index.css";

try {
  ReactDOM.createRoot(document.getElementById("root")).render(
    <React.StrictMode>
      <App />
    </React.StrictMode>
  );
} catch (err) {
  const root = document.getElementById("root");
  if (root) {
    root.innerHTML = `<div style="padding:24px;margin:20px;border-radius:10px;background:#FDF3F3;border:1px solid #F5C6C6;color:#B91C1C;font-family:system-ui,sans-serif;font-size:13px"><b>Mount Error:</b><pre style="white-space:pre-wrap">${String(err?.stack || err)}</pre></div>`;
  }
}
