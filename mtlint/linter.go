package main

import (
	"regexp"
	"strings"
)

type Finding struct {
	Line       int
	Column     int
	Code       string
	Message    string
	Suggestion string
}

type rule struct {
	code       string
	pattern    *regexp.Regexp
	message    string
	suggestion string
}

var rules = []rule{
	{"FILLER", regexp.MustCompile(`(?i)\b(in order to|due to the fact that|at this point in time|it is important to note that)\b`), "Filler phrase", "Replace with a shorter, direct phrase."},
	{"SIGNPOST", regexp.MustCompile(`(?i)\b(let's (dive in|explore|break this down)|here's what you need to know|without further ado)\b`), "Announced transition", "Start with the actual point."},
	{"AIWORD", regexp.MustCompile(`(?i)\b(delv(e|es|ed|ing)|tapestry|pivotal|showcase[sd]?|testament|landscape)\b`), "Frequently overused AI-writing vocabulary", "Use a concrete, context-appropriate word."},
	{"PROMO", regexp.MustCompile(`(?i)\b(vibrant|breathtaking|groundbreaking|must-visit|stunning|nestled)\b`), "Promotional wording", "State the specific feature or fact instead."},
	{"COPULA", regexp.MustCompile(`(?i)\b(serves as|stands as)\b`), "Avoiding a simple 'is' construction", "Use 'is' or a more precise active verb."},
	{"NEGPAR", regexp.MustCompile(`(?i)\b(it's not just|it is not just|not only .{0,100} but also)\b`), "Overused negative parallelism", "State the main claim directly."},
	{"EMDASH", regexp.MustCompile(`[—–]`), "Em dash or en dash found", "Use a comma, colon, parentheses, or rewrite the sentence."},
	{"CURLYQUOTE", regexp.MustCompile(`[“”‘’]`), "Curly quotation mark found", "Use straight quotation marks or remove unnecessary quotes."},
	{"EMOJI", regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`), "Emoji found", "Remove it unless the user requested emojis."},
	{"CHATBOT", regexp.MustCompile(`(?i)\b(i hope this helps|let me know if you'd like|you're absolutely right|great question!)\b`), "Chatbot-style closing or opener", "Remove the conversational artifact and deliver the content."},
}

func parseDisabled(value string) map[string]bool {
	out := make(map[string]bool)
	for _, code := range strings.Split(value, ",") {
		if code = strings.TrimSpace(code); code != "" {
			out[strings.ToUpper(code)] = true
		}
	}
	return out
}

func Lint(text string, disabled map[string]bool) []Finding {
	var findings []Finding
	for line, content := range strings.Split(text, "\n") {
		line++
		for _, r := range rules {
			if disabled[r.code] {
				continue
			}
			for _, loc := range r.pattern.FindAllStringIndex(content, -1) {
				findings = append(findings, Finding{Line: line, Column: loc[0] + 1, Code: r.code, Message: r.message, Suggestion: r.suggestion})
			}
		}
	}
	return findings
}
