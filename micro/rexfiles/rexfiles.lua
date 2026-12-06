VERSION = "1.0.0"

local micro = import("micro")
local buffer = import("micro/buffer")
local util = import("micro/util")
local os = import("os")
local ioutil = import("io/ioutil")
local filepath = import("path/filepath")
local strings = import("strings")
local time = import("time")

-- rex-files starts micro with REX_FILES_DIR set. It drops a path into
-- $REX_FILES_DIR/open to open a file, and reads $REX_FILES_DIR/state to show
-- which files are open, active and unsaved.
local dir = os.Getenv("REX_FILES_DIR")
local interval = time.ParseDuration("150ms")
local lastState = nil

local function bufferOf(pane)
    local ok, buf = pcall(function() return pane.Buf end)
    if ok then
        return buf
    end
    return nil
end

local function eachBuffer(fn)
    local tabs = micro.Tabs()
    for i = 1, #tabs.List do
        local tab = tabs.List[i]
        for j = 1, #tab.Panes do
            local buf = bufferOf(tab.Panes[j])
            if buf ~= nil and buf.AbsPath ~= "" then
                if fn(buf, i, j, tab) then
                    return
                end
            end
        end
    end
end

local function focus(path)
    local found = false
    eachBuffer(function(buf, i, j, tab)
        if buf.AbsPath == path then
            micro.Tabs():SetActive(i - 1)
            tab:SetActive(j - 1)
            found = true
        end
        return found
    end)
    return found
end

local function open(path)
    if focus(path) then
        return
    end
    local buf, err = buffer.NewBufferFromFile(path)
    if err ~= nil then
        micro.InfoBar():Error(err)
        return
    end
    local bp = micro.CurPane()
    if bp.Buf.Path ~= "" or bp.Buf:Modified() then
        bp:AddTab()
        bp = micro.CurPane()
    end
    bp:OpenBuffer(buf)
end

local function state()
    local active = ""
    local bp = micro.CurPane()
    if bp ~= nil and bp.Buf ~= nil then
        active = bp.Buf.AbsPath
    end
    local lines = { tostring(os.Getpid()), os.Getenv("REX_BLOCK"), active }
    eachBuffer(function(buf)
        local mark = " "
        if buf:Modified() then
            mark = "*"
        end
        table.insert(lines, mark .. buf.AbsPath)
        return false
    end)
    return table.concat(lines, "\n") .. "\n"
end

local function writeState()
    local text = state()
    if text == lastState then
        return
    end
    local path = filepath.Join(dir, "state")
    local tmp = path .. ".tmp"
    if ioutil.WriteFile(tmp, text, 420) == nil and os.Rename(tmp, path) == nil then
        lastState = text
    end
end

local function takeRequest()
    local path = filepath.Join(dir, "open")
    local taken = path .. ".taken"
    if os.Rename(path, taken) ~= nil then
        return
    end
    local data, err = ioutil.ReadFile(taken)
    os.Remove(taken)
    if err ~= nil then
        return
    end
    local target = strings.TrimSpace(util.String(data))
    if target ~= "" then
        open(target)
    end
end

local function tick()
    takeRequest()
    writeState()
    micro.After(interval, tick)
end

function init()
    if dir ~= "" then
        micro.After(interval, tick)
    end
end

function onBufferOpen(buf)
    if dir ~= "" then
        buf:SetOptionNative("diffgutter", true)
    end
end

