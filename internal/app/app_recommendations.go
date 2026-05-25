package app

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/types"
)

func (a *App) recommendSessions(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
	if a == nil || a.DB == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	sessions, err := a.DB.ListSessions()
	if err != nil {
		return nil, err
	}
	terms := sessionRecommendationTerms(query)
	now := time.Now()

	sessionTexts := make([]string, 0, len(sessions))
	sessionIndex := make([]types.Session, 0, len(sessions))
	for _, session := range sessions {
		if session.ID == currentSessionID {
			continue
		}
		text := strings.ToLower(session.Title)
		if messages, err := a.DB.GetMessages(session.ID); err == nil {
			text += " " + strings.ToLower(recentMessageText(messages, 6))
		}
		sessionTexts = append(sessionTexts, text)
		sessionIndex = append(sessionIndex, session)
	}

	tfidfVectors, idf := buildTFIDFVectors(sessionTexts, len(sessions))

	queryVec := buildTFIDFQueryVector(terms, idf)

	out := make([]commands.SessionRecommendation, 0, len(sessionIndex))
	for i, session := range sessionIndex {
		cosim := cosineSimilarity(queryVec, tfidfVectors[i])
		if len(terms) > 0 && cosim <= 0 {
			continue
		}
		score := cosim * 10
		if session.MessageCount > 0 {
			score += 1
		}
		ageHours := now.Sub(session.UpdatedAt).Hours()
		if session.UpdatedAt.IsZero() {
			ageHours = 24 * 365
		}
		recency := 4.0 / (1.0 + ageHours/24.0)
		score += recency

		matches := 0
		for _, term := range terms {
			if strings.Contains(sessionTexts[i], term) {
				matches++
			}
		}
		out = append(out, commands.SessionRecommendation{
			Session: session,
			Score:   score,
			Reason:  sessionRecommendationReason(cosim, matches, len(terms), recency),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Session.UpdatedAt.After(out[j].Session.UpdatedAt)
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func buildTFIDFVectors(texts []string, corpusSize int) ([]map[string]float64, map[string]float64) {
	df := make(map[string]int)
	for _, text := range texts {
		seen := make(map[string]struct{})
		for _, term := range tokenizeForTFIDF(text) {
			if _, ok := seen[term]; ok {
				continue
			}
			seen[term] = struct{}{}
			df[term]++
		}
	}
	idf := make(map[string]float64, len(df))
	for term, count := range df {
		idf[term] = math.Log(float64(corpusSize+1) / (float64(count) + 1))
	}
	vectors := make([]map[string]float64, len(texts))
	for i, text := range texts {
		vec := make(map[string]float64)
		termFreq := make(map[string]int)
		total := 0
		for _, term := range tokenizeForTFIDF(text) {
			termFreq[term]++
			total++
		}
		if total == 0 {
			vectors[i] = vec
			continue
		}
		for term, tf := range termFreq {
			normalizedTF := float64(tf) / float64(total)
			vec[term] = normalizedTF * idf[term]
		}
		vectors[i] = vec
	}
	return vectors, idf
}

func buildTFIDFQueryVector(terms []string, idf map[string]float64) map[string]float64 {
	vec := make(map[string]float64)
	total := len(terms)
	if total == 0 {
		return vec
	}
	termFreq := make(map[string]int)
	for _, term := range terms {
		termFreq[term]++
	}
	for term, tf := range termFreq {
		normalizedTF := float64(tf) / float64(total)
		vec[term] = normalizedTF * idf[term]
	}
	return vec
}

func tokenizeForTFIDF(text string) []string {
	fields := strings.Fields(text)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.Trim(f, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(f)) < 2 {
			continue
		}
		out = append(out, strings.ToLower(f))
		out = append(out, cjkBigrams(f)...)
	}
	return out
}

func cosineSimilarity(a, b map[string]float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for k, va := range a {
		vb := b[k]
		dot += va * vb
		normA += va * va
	}
	for _, vb := range b {
		normB += vb * vb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func sessionRecommendationReason(cosim float64, matches int, total int, recency float64) string {
	if total == 0 {
		return fmt.Sprintf("recent activity score %.2f", recency)
	}
	if cosim > 0.8 {
		return fmt.Sprintf("high similarity %.2f", cosim)
	}
	if cosim > 0.4 {
		return fmt.Sprintf("partial match %d/%d, similarity %.2f", matches, total, cosim)
	}
	return fmt.Sprintf("weak match %d/%d, similarity %.2f", matches, total, cosim)
}

func sessionRecommendationTerms(query string) []string {
	fields := strings.Fields(strings.ToLower(query))
	seen := map[string]struct{}{}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.Trim(field, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(field)) < 2 {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
		for _, gram := range cjkBigrams(field) {
			if _, ok := seen[gram]; ok {
				continue
			}
			seen[gram] = struct{}{}
			out = append(out, gram)
		}
	}
	return out
}

func cjkBigrams(text string) []string {
	runes := []rune(strings.ToLower(text))
	out := make([]string, 0, len(runes))
	for i := 0; i < len(runes)-1; i++ {
		if !isCJKRune(runes[i]) || !isCJKRune(runes[i+1]) {
			continue
		}
		out = append(out, string(runes[i:i+2]))
	}
	return out
}

func isCJKRune(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0xF900 && r <= 0xFAFF)
}

func recentMessageText(messages []types.Message, limit int) string {
	if limit <= 0 || limit > len(messages) {
		limit = len(messages)
	}
	start := len(messages) - limit
	if start < 0 {
		start = 0
	}
	var b strings.Builder
	for _, msg := range messages[start:] {
		if msg.Role != types.RoleUser && msg.Role != types.RoleAssistant {
			continue
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				b.WriteString(" ")
				b.WriteString(text.Text)
			}
		}
	}
	return b.String()
}
