// go-chat-cli: 一个最小的 OpenAI 兼容 API 命令行聊天工具
// 用法:
//
//	export OPENAI_API_KEY="sk-xxx"
//	export OPENAI_BASE_URL="https://ark.cn-beijing.volces.com/api/v3"  # 可选, 默认 OpenAI
//	go run .
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Message 对应 OpenAI chat completions 的单条消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

const defaultSystem = "你是一个有用的助手。"

func main() {
	model := flag.String("model", getenv("OPENAI_MODEL", "doubao-pro-4k"), "模型名称")
	baseURL := flag.String("base-url", getenv("OPENAI_BASE_URL", "https://api.openai.com/v1"), "API base URL")
	apiKey := flag.String("key", getenv("OPENAI_API_KEY", ""), "API Key (也可用 OPENAI_API_KEY 环境变量)")
	system := flag.String("system", defaultSystem, "系统提示词")
	prompt := flag.String("prompt", "", "一次性提问后退出（不进入交互模式；stdout 只输出回答）")
	flag.Parse()

	if *apiKey == "" {
		fmt.Fprintln(os.Stderr, "错误: 请设置 OPENAI_API_KEY 或用 --key 传入")
		os.Exit(1)
	}

	client := &http.Client{}

	question := strings.TrimSpace(*prompt)
	if question == "" && !isTerminal(os.Stdin) {
		q, err := readQuestion(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 读取标准输入失败: %v\n", err)
			os.Exit(1)
		}
		question = q
	}
	if question != "" {
		if err := runOnce(client, *baseURL, *apiKey, *model, *system, question, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "请求失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	history := []Message{{Role: "system", Content: *system}}

	fmt.Printf("go-chat-cli  (模型: %s, 端点: %s)\n", *model, *baseURL)
	fmt.Println("输入 /reset 清空对话, /exit 退出")
	fmt.Println("---")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("你> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "/exit" || input == "/quit" {
			fmt.Println("再见!")
			return
		}
		if input == "/reset" {
			history = []Message{{Role: "system", Content: *system}}
			fmt.Println("[对话已清空]")
			continue
		}

		history = append(history, Message{Role: "user", Content: input})

		fmt.Print("AI> ")
		full, err := streamChat(client, *baseURL, *apiKey, *model, history)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\n请求失败: %v\n", err)
			// 失败时回退刚加的 user 消息,避免历史污染
			history = history[:len(history)-1]
			continue
		}
		fmt.Println()
		history = append(history, Message{Role: "assistant", Content: full})
	}
}

// streamChat 发起流式请求,把 delta 打印到 stdout,返回完整回复
func streamChat(client *http.Client, baseURL, apiKey, model string, history []Message) (string, error) {
	return streamChatTo(os.Stdout, client, baseURL, apiKey, model, history)
}

// streamChatTo 与 streamChat 相同,但把流式增量写到指定 writer,便于非交互模式与测试复用
func streamChatTo(out io.Writer, client *http.Client, baseURL, apiKey, model string, history []Message) (string, error) {
	url := strings.TrimRight(baseURL, "/") + "/chat/completions"
	body := chatRequest{Model: model, Messages: history, Stream: true}
	buf, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewReader(buf))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}
		var chunk chatResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil {
			msg := strings.TrimSpace(chunk.Error.Message)
			if msg == "" {
				msg = "unknown error"
			}
			return full.String(), fmt.Errorf("API 返回错误: %s", msg)
		}
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta.Content
			if delta != "" {
				fmt.Fprint(out, delta)
				full.WriteString(delta)
			}
		}
	}
	return full.String(), scanner.Err()
}

// buildHistory 组装一次性请求的消息:系统提示词为空时回落到默认值
func buildHistory(system, question string) []Message {
	sys := strings.TrimSpace(system)
	if sys == "" {
		sys = defaultSystem
	}
	return []Message{
		{Role: "system", Content: sys},
		{Role: "user", Content: question},
	}
}

// runOnce 非交互执行一次问答:只把回答写进 out,不打印 banner 与提示符
func runOnce(client *http.Client, baseURL, apiKey, model, system, question string, out io.Writer) error {
	full, err := streamChatTo(out, client, baseURL, apiKey, model, buildHistory(system, question))
	if err != nil {
		return err
	}
	if !strings.HasSuffix(full, "\n") {
		fmt.Fprintln(out)
	}
	return nil
}

// readQuestion 把管道/重定向进来的内容当作一个问题,保留内部换行并去掉首尾空白
func readQuestion(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// isTerminal 判断标准输入是否连着终端;判断不了时按交互模式处理,避免误把用户卡住
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return true
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
