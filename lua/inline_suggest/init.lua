local M = {}

local job_id = -1

function M.setup(opts)
    local plug_path = vim.fn.fnamemodify(debug.getinfo(1, "S").source:sub(2), ":h:h:h")
    local bin_path = plug_path .. "/bin/inline_suggest"

    if vim.fn.filereadable(bin_path) == 0 then
        vim.notify("Inline suggest: Go binary not found. Compiling", vim.log.levels.WARN)
        local build_cmd = {"go", "build", "-o", bin_path, "./cmd/inline_suggest"}
        local build_job = vim.fn.jobstart(build_cmd, {
            cwd = plug_path,
            on_exit = function(_, exit_code)
                if exit_code ~= 0 then
                    vim.notify("Inline Suggest: Build failed", vim.log.levels.ERROR)
                end
            end,
        })
        vim.fn.jobwait({build_job})
        --if vim.fn.filereadable(bin_path) == 0 then return end
    end

    job_id = vim.fn.jobstart( { bin_path }, { rpc = true })

    if job_id > 0 then
        M.setup_autocmds()
        M.setup_keymaps()
    end
end

-- 起動イベント
function M.setup_autocmds()
    local group = vim.api.nvim_create_augroup("InlineSuggest", {clear = true})

    vim.api.nvim_create_autocmd(
        { "TextChangedI", "CursorMovedI" },
        {
            group = group,
            pattern = "*",
            callback = function()
                pcall(vim.rpcnotify, job_id, "GhostTextUpdate", "ping")
            end,
        }
    )

    vim.api.nvim_create_autocmd(
        { "InsertLeave" },
        {
            group = group,
            pattern = "*",
            callback = function()
                local ns_id = vim.api.nvim_create_namespace("inline_suggest")
                vim.api.nvim_buf_clear_namespace(0, ns_id, 0, -1)
            end,
        }
    )
end

function M.setup_keymaps()
    vim.keymap.set("i", "<C-g>",
    function()
        vim.rpcnotify(job_id, "GhostTextUpdate", "ping")
    end,
    {
        silent = true
    })

    -- テスト用
    vim.keymap.set("i", "<C-s>", function()
        local ns_id = vim.api.nvim_create_namespace("inline_suggest")
        local cursor = vim.api.nvim_win_get_cursor(0)
        local row, col = cursor[1] - 1, cursor[2]

        -- Go側の v.SetBufferExtmark(...) がやるはずの描画処理をLuaで再現！
        vim.api.nvim_buf_set_extmark(0, ns_id, row, col, {
            virt_text = { { "fmt.Println(\"Hello\")", "Comment" } },
            virt_text_pos = "inline",
            hl_mode = "combine",
        })
    end, { silent = true })

    vim.keymap.set("i", "<Tab>",
    function()
        local ns_id = vim.api.nvim_create_namespace("inline_suggest")
        local cursor = vim.api.nvim_win_get_cursor(0)
        local row, col = cursor[1] - 1, cursor[2]
        local extmarks = vim.api.nvim_buf_get_extmarks(0, ns_id, {row, 0}, {row, -1}, {details = true})
        if #extmarks > 0 then
            local details = extmarks[1][4]
            if details.virt_text and #details.virt_text > 0 then
                local suggest_text = details.virt_text[1][1]
                local line = vim.api.nvim_get_current_line()
                local new_line = string.sub(line, 1, col) .. suggest_text .. string.sub(line, col + 1)
                vim.api.nvim_set_current_line(new_line)
                vim.api.nvim_win_set_cursor(0, {row + 1, col + string.len(suggest_text)})
                vim.api.nvim_buf_clear_namespace(0, ns_id, 0, -1)
                return
            end
        end
        vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes("<Tab>", true, false, true), "n", true)
    end, { silent = true })
end

return M
