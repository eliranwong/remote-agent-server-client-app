# Feature Guide: Configurable File Tree, Reader, Splitter & Remote File Sync

---

## Where Files Are Stored & How Editing Works

**All workspace files live exclusively on the remote server** — the client app does not duplicate or sync your workspace onto your phone or laptop disk.

1. **Reading:** Clicking a file in the Left Drawer (or a file link in chat) fetches it from the server via `GET /api/workspaces/:ws/file?path=...`.
2. **Editing & Saving:** Clicking **✏️ Edit** opens the text editor. Saving (`Save` button or `⌘S` / `Ctrl+S` inside the editor) sends `PUT /api/workspaces/:ws/file` directly back to the server.
3. **Conflict Protection (`409 Conflict`):** Every save includes the file's `modTime` from when you opened it. If an agent (or another user) modified the file on the server while you were editing it, the server rejects the stale write with HTTP `409` and the Reader displays a warning bar letting you choose:
   - **Reload Server Version** (discard your draft and load the latest file), or
   - **Overwrite Server** (force-save your draft).
4. **Auto-Reload After Agent Turns:** Whenever an agent finishes a turn in a tab, if the currently open file in that tab changed on disk (and you do not have unsaved edits), the Reader refreshes it automatically.

---

## Two-Layer Configurable File Tree

Because every agentic workspace has a different directory structure, folder visibility is configurable in two layers:

1. **Server-Side (`server.yaml` — security boundary & defaults):**
   - Configure explicit `files.roots` (each with optional custom `label`, `sort: "asc" | "desc"`, `read_only: true`, and `extensions`), **or** omit `roots` / use `roots: ["*"]` to auto-discover all non-ignored folders.
   - Honors `.gitignore` and default ignore rules (`.git`, `.env*`, `node_modules`, `.venv`, `__pycache__`), and blocks path traversal and symlink escapes.
2. **Client-Side (Left Drawer — personal view per workspace):**
   - Hover any top-level folder to **Pin (`📌`)** it to the top or **Hide (`🙈`)** it from your view.
   - Toggle hidden folders with the **`👁`** button in the file tree header, or reset filters in Settings.
   - Filter files in real time with the search box.

---

## Reader Panel: Formats, Tables, Splitter & Maximize Mode

### Supported File Formats
- **Markdown (`.md`, `.mdx`):** Rich rendered preview + raw text editor + clickable internal file links.
- **CSV / TSV (`.csv`, `.tsv`):** Interactive sticky-header table preview + raw editor.
- **JSON (`.json`, `.jsonl`):** Pretty-printed formatted view + raw editor.
- **Code & Plain Text (`.py`, `.go`, `.ts`, `.yaml`, `.log`, etc.):** Monospace viewer + editor.
- **Images (`.png`, `.jpg`, `.gif`, `.webp`, `.svg`):** Inline responsive preview.
- **PDF & Binary:** Embedded PDF preview and direct raw file download (`⬇`).

### Readable Table Rendering
- Every Markdown and CSV table is wrapped in a horizontally scrollable container (`.md-table-wrap` / `.csv-wrap`) with smooth touch scrolling.
- Column 1 enforces a readable minimum width (`min-width: 145px` for Markdown, `120px` for CSV) with `word-break: normal` so labels never collapse into single-character vertical columns.
- Headers stay sticky at the top with subtle alternating row striping for long financial or analytical tables.

### Draggable Splitter (Desktop)
- When a file is open alongside the conversation on desktop (`> 860px`), drag the vertical handle between the Conversation and Reader panes to resize them smoothly (22%–78%).
- Your split ratio is saved automatically in `localStorage`.
- **Double-click** the splitter handle to reset to 50/50.

### Maximize / Restore Reader (`⤢` / `⤡`)
- Click **`⤢ Maximize`** in the Reader header to hide the Conversation pane and expand the Reader to full width for focused reading of wide reports and tables.
- Click **`⤡ Restore`** (or press **`Esc`**) to return to split view.
