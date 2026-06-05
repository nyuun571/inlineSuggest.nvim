package editor

import (
	"strings"

	"github.com/neovim/go-client/nvim"
)

func GetCursorContext(v *nvim.Nvim) (prefix, suffix string, row, col int, err error) {
	window, err := v.CurrentWindow()
	if err != nil {
		return "", "", 0, 0, err
	}
	cursor, err := v.WindowCursor(window)
	if err != nil {
		return "", "", 0, 0, err
	}
	row, col = cursor[0]-1, cursor[1]

	buffer, err := v.CurrentBuffer()
	if err != nil {
		return "", "", 0, 0, err
	}
	lines, err := v.BufferLines(buffer, 0, -1, false)
	if err != nil || len(lines) == 0 {
		return "", "", 0, 0, err
	}

	for i, line := range lines {
		text := string(line)
		if i < row {
			prefix += text + "\n"
		} else if i == row {
			// col がバイト長を超えないようにクランプ
			c := col
			if c > len(text) {
				c = len(text)
			}
			prefix += text[:c]
			suffix += text[c:] + "\n"
		} else {
			suffix += text + "\n"
		}
	}
	return prefix, suffix, row, col, nil
}

func DrawGhostText(v *nvim.Nvim, nsID int, row, col int, text string) error {
	buffer, _ := v.CurrentBuffer()
	v.Call("nvim_buf_clear_namespace", nil, buffer, nsID, 0, -1)
	
	if text == "" {
		return nil
	}

	lines := strings.Split(text, "\n")

	extmarkOpts := map[string]interface{}{
		"virt_text":     [][]interface{}{{lines[0], "Comment"}},
		"virt_text_pos": "inline",
		"hl_mode":       "combine",
	}

	// 複数行の場合、2行目以降は virt_lines で描画
	if len(lines) > 1 {
		var virtLines [][][]interface{}
		for _, line := range lines[1:] {
			virtLines = append(virtLines, [][]interface{}{{line, "Comment"}})
		}
		extmarkOpts["virt_lines"] = virtLines
	}

	return v.Call("nvim_buf_set_extmark", nil, buffer, nsID, row, col, extmarkOpts)
}
