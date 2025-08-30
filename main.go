package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"time"
)

func stripTelnetIAC(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	const IAC = 255
	out := make([]byte, 0, len(b))
	i := 0
	for i < len(b) {
		if b[i] == IAC {
			i++
			if i >= len(b) {
				break
			}
			cmd := b[i]
			if cmd == 251 || cmd == 252 || cmd == 253 || cmd == 254 {
				i++
			}
			i++
			continue
		}
		out = append(out, b[i])
		i++
	}
	return out
}

type Player struct {
	score int
	step  int
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	log.Printf("新连接: %s", addr)

	conn.SetDeadline(time.Now().Add(60 * time.Minute))

	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	write := func(s string) {
		_, _ = w.WriteString(s)
		_ = w.Flush()
	}

	player := &Player{score: 0, step: 0}
	// Welcome banner
	write("❤️ fx互动小程序 ❤️\r\n")
	write("输入 'help' 查看指令。\r\n")
	prompt := "> "
	loveNum := 0
	var startGame bool

	for {
		write(prompt)

		line, err := r.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				log.Printf("客户端断开: %s", addr)
			} else {
				log.Printf("读取错误 (%s): %v", addr, err)
			}
			return
		}

		line = stripTelnetIAC(line)
		line = bytes.TrimRight(line, "\r\n")
		cmd := strings.TrimSpace(string(line))

		if cmd == "" {
			continue
		}
		switch strings.ToLower(cmd) {
		case "bye":
			write("Bye, 请告诉我你还期待下次互动吗？\r\n")
			return
		case "help":
			write("可用指令：\r\n")
			write("  help\t- 显示指令说明\r\n")
			write("  score\t- 查看你的得分\r\n")
			write("  start\t- 开始冒险\r\n")
			write("  game\t- 开始咯咯咯咯\r\n")
			write("  next\t- 进入下一关\r\n")
			write("  time\t- 查看系统时间\r\n")
			write("  love\t- 表达一下你的爱意吧\r\n")
			write("  bye\t- 退出互动\r\n")
			write("  最终解释权归陈先生所有，哈哈哈\t- 查看系统时间\r\n")
		case "time":
			write(fmt.Sprintf("我的系统我做主！！！陈先生的系统时间: %s\r\n", "2025-08-29 5:20:00"))
			write("想查看系统时间吗？那你输入 'shijian' 吧～\r\n")
		case "shijian":
			write("自己看表去！\r\n")
			write("哈哈哈，被刷了吧，看你可怜，给你加 10 分吧\r\n")
			player.score += 10
		case "start":
			write("Game Start, 无聊的闯关开始啦～\r\n")
			startGame = true
			write("输入 'game' 开始游戏～, 哦豁，就是那个无聊什么都没有，让你多走一步！嘻嘻\r\n")
		case "game":
			if !startGame {
				write("请先输入 start 开始腻！！！\r\n")
				continue
			}
			if player.step == 0 {
				write("🌌 欢迎来到魔幻世界\r\n")
				write("只有答对问题，才能继续前进。\r\n")
				write("问题：距离 2018.7.25 过去多久了？请输入\r\n")
				player.step = 1
			} else {
				write("你已经开始游戏了，别开始了啦，算啦，看你这么想玩，给你加 1 分吧\r\n")
				player.score += 1
			}

		case "love":
			if loveNum == 0 && player.step < 4 {
				write("又不按照规定来, 鉴于你表达了对我的爱慕，给你加 10 分吧\r\n")
				player.score += 10
			}
			if loveNum == 1 {
				write("又来偷跑，鉴于你表达了对我的浓浓爱意, 算了再给你加 10 分吧\r\n")
				player.score += 10
			}
			if loveNum == 2 {
				write("真以为每次都给你加分呢，别想了，要不你再试试呢？\r\n")
			}
			if loveNum > 2 {
				write("哈哈哈, 上当了吧，不给你加分啦～～～\r\n")
			}
			loveNum++
			continue
		case "score":
			write(fmt.Sprintf("🌟 当前积分: %d\r\n", player.score))
		case "next":
			switch player.step {
			case 2:
				write("🔮 欢迎来到【默契测试】\r\n")
				write("问题：如果我只能带一样东西去荒岛，你觉得我会带什么？\r\n")
				write("A. 你\r\n")
				write("B. 食物\r\n")
				write("C. 工具，自己岛上开造\r\n")
				write("D. 你的废话爱心日记\r\n")
				write("请输入你的答案：\r\n")
				player.step = 3
			case 4:
				write("✨ 来到【未来幻想】\r\n")
				write("问题：我们下一站的旅行地是哪里？\r\n")
				write("A. 云南\r\n")
				write("B. 马来西亚\r\n")
				write("C. 济州岛\r\n")
				write("D. 川西\r\n")
				player.step = 5
			case 6:
				write("🎁 这是【最终挑战】\r\n")
				write("问题：如果 18 岁的你遇见现在的我，你觉得你会说什么？\r\n")
				write("（悄悄告诉你，出题人自己主观给你加分腻！！！\r\n")
				player.step = 7
			default:
				write("当前没有新的关卡可进入～\r\n")
			}
		default:
			if player.step == 1 {
				if val, _ := strconv.Atoi(cmd); val == daysSince(time.Date(2018, 7, 25, 0, 0, 0, 0, time.Local)) { // 你自己替换真实答案
					write("✅ 回答正确！+20 分\r\n")
					player.score += 20
					player.step = 2
					write("输入 'next' 进入下一关～\r\n")
				} else {
					write("❌ 侬脑子瓦特啦，再想想～\r\n")
				}
			}
			// 特殊关卡回答逻辑
			if player.step == 3 {
				// 荒岛默契测试
				ans := strings.ToLower(cmd)
				if strings.Contains(ans, "a") {
					write("💡 真懂我！+20 分\r\n")
					player.score += 20
				} else {
					write("哈哈，不管答案是什么，你的答案就是答案～ +10 分\r\n")
					player.score += 10
				}
				player.step = 4
				write("输入 'next' 前往下一关～\r\n")
			}
			if player.step == 5 {
				// 旅行地
				ans := strings.ToLower(cmd)
				if strings.Contains(ans, "a") || strings.Contains(ans, "d") {
					write("✈️ 你猜中了我想去的！+20 分\r\n")
					player.score += 20
				} else {
					write("🌍 好的！记下来！加入行程List！+10 分\r\n")
					player.score += 10
				}
				player.step = 6
				write("输入 'next' 前往最终挑战～\r\n")

			}
			if player.step == 7 {
				write("你真是那个腻，那个棒呀！玩完咯～～～～\r\n")
				player.step = 8
				write("积分肯定是可以兑换点东西的，但是不在这个服务上，哈哈哈哈，需要你贿赂一下\"出题人\"。\r\n")
			}
		}
	}
}

// 计算从指定日期到现在的天数
func daysSince(date time.Time) int {
	now := time.Now()
	duration := now.Sub(date)
	return int(duration.Hours() / 24)
}

func main() {
	listenAddr := ":725"
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("无法监听 %s: %v", listenAddr, err)
	}
	defer ln.Close()
	log.Printf("互动服务器启动，Telnet 连接端口 %s", listenAddr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go handleConn(conn)
	}
}
