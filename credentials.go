package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const tunnelHelp = `1. 在你自己的电脑上打开终端。将 USER、SERVER 和 22 换为实际 SSH 用户、地址和端口。
   ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
2. 首次连接请核对服务器指纹。登录后保持终端运行，无输出通常正常。
3. 在本机浏览器打开 http://127.0.0.1:19180/ ，输入服务器端 sudo sitepilot menu 中的令牌。
4. Ctrl+C 关闭隧道。无需开放公网 9180。若本机端口被占用，请同时更改命令和网址中的 19180。`

func interactive() bool {
	for _, f := range []*os.File{os.Stdin, os.Stdout} {
		st, err := f.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}

func (c *console) showKey() {
	fmt.Fprintln(c.out, "网页登录令牌 · 由系统随机生成，请立即保存到密码管理器，不要分享或截图。")
	fmt.Fprintln(c.out, c.token)
	fmt.Fprintln(c.out, "忘记时可用 sudo sitepilot reset-token 重新生成，菜单 13 查看 SSH 隧道。")
}

func writeKey(path, value string) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".token-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err = temp.WriteString(value + "\n"); err == nil {
		err = temp.Sync()
	}
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}

func rotateKey(path string, restart func() error) (string, error) {
	old, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	key := newID() + newID()
	if err = writeKey(path, key); err != nil {
		return "", err
	}
	if err = restart(); err != nil {
		if writeKey(path, strings.TrimSpace(string(old))) != nil || restart() != nil {
			return "", errors.New("令牌切换失败，请运行 sudo sitepilot token 和 sitepilot doctor 核对服务")
		}
		return "", errors.New("重启失败，已恢复原令牌")
	}
	return key, nil
}

func restartPanel() error {
	if err := exec.Command("systemctl", "restart", "sitepilot.service").Run(); err != nil {
		return err
	}
	if !panelReady(8 * time.Second) {
		return errors.New("面板启动超时")
	}
	return nil
}

func (c *console) reset() error {
	if !interactive() {
		return errors.New("请在交互终端执行 sudo sitepilot reset-token，避免令牌进入日志")
	}
	if c.ask("重置会让旧令牌失效，所有浏览器需要重新登录。输入 RESET 确认，其他输入取消") != "RESET" {
		return errors.New("已取消，原令牌未变")
	}
	key, err := rotateKey("/etc/sitepilot/token", restartPanel)
	if err != nil {
		return err
	}
	c.token = key
	_ = os.Remove("/etc/sitepilot/.first")
	fmt.Fprintln(c.out, "新令牌已生成，旧令牌已失效。")
	c.showKey()
	return nil
}
