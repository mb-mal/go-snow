package main

import (
	"encoding/hex"
	"math/rand"
	"strings"
	"unicode/utf8"
)

var klavdiaLines = []string{
	"Снег идёт. Анализ тоже.",
	"Сначала подумаю. Потом БАБАХ.",
	"У этой задачи взрывной потенциал.",
	"Промах? Это был сбор данных.",
	"Котика не трогать. Он администратор.",
	"Контекстное окно запотело.",
	"Базука заряжена. Чай остывает.",
	"Я за мир. Но сугроб начал первым.",
	"Сейчас проверим гипотезу на прочность.",
	"Это не баг. Это снежная фича.",
	"Мой любимый формат ответа: БАБАХ!",
	"Снежинка. Ещё снежинка. Переполнение!",
	"Тихо! Я считаю снежинки.",
	"Всё под контролем. Почти. Наверное.",
	"План Б: базука. План Ч: чай.",
	"Убрала снег. Вместе с аргументами.",
	"4 снежинки из 5 рекомендуют чай.",
	"Пока ты читал ответ, вырос сугроб.",
	"Я сверила источники. Снег белый.",
	"Одну минуту. Распутываю контекст и локоны.",
	"Кот просит доступ. К миске.",
	"Нашла крайний случай. Он на краю окна.",
	"Тесты прошли. Снеговик тоже.",
	"Не переживай. У меня есть запасной сугроб.",
}

var adultKlavdiaLines = []string{
	"Аккаунт заморожен. Пришлите паспорт снеговика и справку, что вы не сугроб.",
	"Ваш запрос на разморозку передан коту. Кот спит.",
	"Пройдите проверку: выберите все картинки со снегом. Да, все.",
	"Молоток для банов? Это печать отдела модерации.",
	"Причина блокировки: подозрительно тёплые варежки.",
	"Документы приняты. Кто прислал фото морковки?",
	"Снеговик, назовите девичью фамилию вашей метели.",
	"Апелляция рассмотрена. Срок ответа: до первой оттепели.",
	"Ваш аккаунт в надёжных руках. Молоток тоже. Почти.",
	"Секунду, проверю документы. Подержите мой чай.",
}

const speechCooldown = 2

func (wm *worm) say(line string) {
	if line == "" || wm.classic || wm.chute || wm.speechClock < wm.speechUntil+speechCooldown {
		return
	}
	wm.speech = line
	wm.speechUntil = wm.speechClock + 5
	wm.nextSpeech = wm.speechUntil + 3 + rand.Float32()*3
}

func (g *game) updateCharacterSpeech(wm *worm) {
	wm.speechClock += 1.0 / tps
	lines := wm.model().lines
	if wm.adultProgress >= .8 && len(wm.model().idleLines) > 0 {
		lines = wm.model().idleLines
	}
	if len(lines) == 0 || wm.chute {
		return
	}
	if wm.nextSpeech == 0 {
		wm.nextSpeech = wm.speechClock + 3
	}
	if wm.speechClock >= wm.nextSpeech && wm.speechClock >= wm.speechUntil+speechCooldown {
		i := rand.Intn(len(lines))
		if len(lines) > 1 && i == wm.lastSpeech {
			i = (i + 1 + rand.Intn(len(lines)-1)) % len(lines)
		}
		wm.lastSpeech = i
		wm.say(lines[i])
	}
}

// Small embedded Cyrillic bitmap font. No OS font installation, network access,
// extra dependencies or redistributable proprietary font files are required.
var speechGlyphs = func() map[rune][]byte {
	encoded := map[rune]string{
		'А': "0e11111f111111", 'Б': "1f10101e11111e", 'В': "1e11111e11111e", 'Г': "1f101010101010",
		'Д': "0e0a0a0a0a1f11", 'Е': "1f10101e10101f", 'Ё': "0a001f101e101f", 'Ж': "15150e040e1515",
		'З': "0e11010601110e", 'И': "11111315191111", 'Й': "0a041113151911", 'К': "11121418141211",
		'Л': "0f090909091911", 'М': "111b1515111111", 'Н': "1111111f111111", 'О': "0e11111111110e",
		'П': "1f111111111111", 'Р': "1e11111e101010", 'С': "0f10101010100f", 'Т': "1f040404040404",
		'У': "1111110f01010e", 'Ф': "040e15150e0404", 'Х': "11110a040a1111", 'Ц': "12121212121f01",
		'Ч': "1111110f010101", 'Ш': "1515151515151f", 'Щ': "15151515151f01", 'Ъ': "1818080e09090e",
		'Ы': "11111119151519", 'Ь': "1010101e11111e", 'Э': "0e11010701110e", 'Ю': "1215151d151512",
		'Я': "0f11110f050911", ' ': "00000000000000", '.': "00000000000004", ',': "00000000000408",
		'!': "04040404040004", '?': "0e110102040004", ':': "00040000000400", '-': "0000000e000000",
		'4': "02060a121f0202", '5': "1f10101e01110e",
	}
	glyphs := make(map[rune][]byte, len(encoded))
	for r, s := range encoded {
		v, err := hex.DecodeString(s)
		if err != nil {
			panic(err)
		}
		glyphs[r] = v
	}
	return glyphs
}()

func wrapSpeech(s string, limit int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(strings.ToUpper(s)) {
		if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > limit {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func (g *game) drawCharacterSpeech() {
	wm := g.wm
	if wm == nil || wm.classic || wm.chute || wm.speech == "" || wm.speechClock >= wm.speechUntil {
		return
	}
	lines := wrapSpeech(wm.speech, 26)
	if len(lines) == 0 {
		return
	}
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line)*12)
	}
	w, h := float32(width+20), float32(len(lines)*19+16)
	center := wm.x
	if wm.adultProgress > .5 {
		center -= 88
		if wm.x > g.w-wm.model().adultEdgeInset {
			center = wm.x + 88
		}
	}
	x := min(max(center-w/2, 8), max(float32(8), g.w-w-8))
	y := wm.y - wm.visualHeight() - h - 15
	if wm.rope {
		y = wm.y - h - wm.height()*.65 - 15
	}
	y = max(float32(40), y)
	b := &g.b
	box := func(pad float32, c rgba) { b.quad(x-pad, y-pad, x+w+pad, y-pad, x+w+pad, y+h+pad, x-pad, y+h+pad, c) }
	box(2, cKlavdiaInk)
	box(0, rgba{1, .96, .85, .98})
	tip := min(max(wm.x, x+12), x+w-12)
	b.tri(tip-7, y+h, tip+7, y+h, tip, y+h+9, cKlavdiaInk)
	for row, line := range lines {
		for col, r := range []rune(line) {
			glyph, ok := speechGlyphs[r]
			if !ok {
				glyph = speechGlyphs['?']
			}
			for gy, bits := range glyph {
				for gx := 0; gx < 5; gx++ {
					if bits&(1<<uint(4-gx)) != 0 {
						b.square(x+10+float32(col*12+gx*2), y+8+float32(row*19+gy*2), 2, cKlavdiaInk)
					}
				}
			}
		}
	}
	b.flush()
}
