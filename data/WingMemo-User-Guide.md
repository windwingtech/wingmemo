---
background-color: #e3f2fd
---

---block---
id: guide-1
created_time: 2026-11-28 09:14
modified_time: 2026-11-28 09:14
---block---
# 📝 Welcome to WingMemo

WingMemo is a minimalist, high-performance local note-taking tool built with Wails v3 and Go. All your data (text and images) is stored securely on your local disk, with zero cloud dependency.

## 🎯 Core Actions
- **Search**: The top search bar supports **fuzzy search**. Type a group name or note file name and press Enter to search globally.
- **Folder Tree Navigation**: Click the floating 📂 (folder) icon on the right to expand the full data folder tree, then click any node to jump quickly.
- **New Note / Folder**: On the home page, click “＋ New Note” or “📁 ＋ New Folder”.
- **Edit & Preview**: Click a block's content to enter edit mode, then click “Preview” to see the rendered result (Markdown supported).
- **Drag to Sort**: Hold the 2×2 dot handle at the top-left of a block and drag up or down to reorder blocks.
- **Move & Delete**: Hover over a note or folder card; move and delete buttons appear in the top-right corner. You can move notes/folders to any level.
- **Cleanup**: Click the 🧹 (broom) icon to the right of the top search bar to clean up all unreferenced orphaned images in one click.

---block---
id: guide-2
created_time: 2026-11-28 09:14
modified_time: 2026-11-28 09:14
---block---
# 🖼️ Images & Paste

- **Direct Paste**: In an edit block, just press `Ctrl+V` to paste a screenshot or image.
- **Auto Linking**: Images are automatically saved into the `assets/` folder next to the current note, and a reference is generated in the Markdown. When you delete a note or block, its linked images are cleaned up automatically.

---block---
id: guide-3
created_time: 2026-11-28 09:14
modified_time: 2026-11-28 09:14
---block---
# 💻 Code Highlighting

Code highlighting for many languages is supported. Just add the language name at the start of a code block (e.g. ```javascript):

```javascript
function helloWails() {
  const msg = "Hello Wails!";
  console.log(msg);
  return true;
}
```

---block---
id: guide-4
created_time: 2026-11-28 09:14
modified_time: 2026-11-28 09:14
---block---
# 🧠 Mind Maps & Flowcharts

Use the ```mermaid syntax to draw beautiful flowcharts or mind maps directly in your notes:

```mermaid
graph TD
  A[Get Started] --> B{What do you want to do?}
  B -- Capture ideas --> C[New Note]
  B -- Organize logic --> D[Draw Flowchart]
  B -- Organize code --> E[Insert Code Block]
  C --> F[Save & Export]
  D --> F
  E --> F
```

---block---
id: guide-5
created_time: 2026-11-28 09:14
modified_time: 2026-11-28 09:14
---block---
# ⚙️ Advanced Settings & Quick Launch

- **Config File**: Click the ⚙️ gear icon in the top-right corner to open the `.env` config file.
- **Single / Multi Window**: Set `SINGLE_WINDOW=true` in the config to enable a browser-like tabbed mode.
- **Quick Launch**: Launch quickly from the command line with `wingmemo.exe --new` (new note) or `wingmemo.exe --last` (open last note).
