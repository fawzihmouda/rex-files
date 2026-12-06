-- rex-files: the rex_files_toggle action opens or closes the file tree on the
-- left of the current tab. Load it from init.lua with dofile, then bind a key.
do
  local TERMINAL = "com.superlogical.terminal"
  local LABEL = "rex-files"
  -- This file is installed as PREFIX/share/rex-files/rex-files.lua.
  local PREFIX = debug.getinfo(1, "S").source:gsub("^@", ""):match("^(.*)/share/rex%-files/[^/]*$")
  local state = os.getenv("XDG_STATE_HOME")
  if not (state and state:sub(1, 1) == "/") then state = os.getenv("HOME") .. "/.local/state" end
  local WIDTH_FILE = state .. "/rex-files/width"

  -- The tree's share of the window, as it last saved it.
  local function saved_share()
    local f = io.open(WIDTH_FILE)
    local share = f and f:read("*n")
    if f then f:close() end
    return share and share > 0.05 and share < 0.9 and share or 0.2
  end

  -- The terminal reports its folder as a file:// URL.
  local function dir_of(block_id)
    local r = rex.block.call(TERMINAL, "pwd", { block_id = block_id })
    local path = (r and r.pwd or "")
      :gsub("^file://[^/]*", "")
      :gsub("%%(%x%x)", function(h) return string.char(tonumber(h, 16)) end)
    return path ~= "" and path or os.getenv("HOME")
  end

  local function find_tree(window)
    for _, b in ipairs((rex.session.list_blocks{} or {}).blocks or {}) do
      if b.window_id == window and b.label == LABEL then
        return b.block_id
      end
    end
  end

  -- The tree goes beside the whole tab, so it spans its full height.
  local function layout_root(window)
    for _, w in ipairs((rex.session.view{} or {}).windows or {}) do
      if w.window_id == window then
        for _, l in ipairs(w.layers or {}) do
          if l.kind == "tiled" and l.layout then
            return l.layout.split and l.layout.split.split_id or l.layout.block_id
          end
        end
      end
    end
  end

  rex.action{
    name = "rex_files_toggle",
    title = "Toggle File Tree",
    category = "View",
    run = function(ctx)
      local info = rex.session.describe_block{ block_id = ctx.block_id }
      local window = info and info.block and info.block.window_id
      local tree = find_tree(window)
      if tree then
        local _, err = rex.call("block.close", { session_id = ctx.session_id, block_id = tree })
        if err then error(err, 0) end
        return
      end
      local dir = dir_of(ctx.block_id)
      local res, err = rex.session.new_split{
        anchor_id = layout_root(window) or ctx.block_id,
        direction = "horizontal",
        side = "before",
        focus = true,
        layout = rex.layout.block{
          flavor = TERMINAL .. ".shell",
          label = LABEL,
          options = {
            cwd = dir,
            shell = "none",
            command = { PREFIX .. "/bin/rex-files", "--anchor", ctx.block_id, "--window", window, dir },
          },
        },
      }
      if err then error(err, 0) end
      -- Rex ignores a ratio on new splits, and undoes a resize sent before
      -- it has placed the pane. Config actions can't sleep, so wait in exec.
      rex.exec({ "/bin/sleep", "0.1" })
      local _, rerr = rex.session.resize_pane{
        session_id = ctx.session_id,
        before_block_id = res.block_ids[1],
        after_block_id = ctx.block_id,
        direction = "horizontal",
        ratio = saved_share(),
      }
      if rerr then error(rerr, 0) end
    end,
  }
end
