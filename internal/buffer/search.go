package buffer


// SearchResult represents the result of a search operation.
type SearchResult struct {
	Found    bool
	Line     int // Line index where match was found (-1 if not found)
	Col      int // Column index where match starts
	MatchLen int // Length of the matched string in runes
	Start    LineCol
	End      LineCol
}

// ForwardSearch performs a forward search for the given pattern starting from the cursor position.
// It searches the current line first, then proceeds line by line.
func (b *Buffer) ForwardSearch(pattern string) SearchResult {
	if pattern == "" {
		return SearchResult{Found: false}
	}

	patternRunes := []rune(pattern)
	totalLen := len(patternRunes)

	// Search from current cursor position to end of current line
	if b.cursorCol < len(b.lines[b.cursorLine]) {
		lineRunes := []rune(b.lines[b.cursorLine])
		if idx := findInRunes(lineRunes[b.cursorCol:], patternRunes); idx >= 0 {
			actualIdx := b.cursorCol + idx
			return SearchResult{
				Found:    true,
				Line:     b.cursorLine,
				Col:      actualIdx,
				MatchLen: totalLen,
				Start:    LineCol{b.cursorLine, actualIdx},
				End:      LineCol{b.cursorLine, actualIdx + totalLen},
			}
		}
	}

	// Search remaining lines
	for line := b.cursorLine + 1; line < len(b.lines); line++ {
		lineRunes := []rune(b.lines[line])
		if idx := findInRunes(lineRunes, patternRunes); idx >= 0 {
			return SearchResult{
				Found:    true,
				Line:     line,
				Col:      idx,
				MatchLen: totalLen,
				Start:    LineCol{line, idx},
				End:      LineCol{line, idx + totalLen},
			}
		}
	}

	// If not found in remaining lines, wrap around and search from beginning
	if b.cursorLine > 0 {
		for line := 0; line < b.cursorLine; line++ {
			lineRunes := []rune(b.lines[line])
			if idx := findInRunes(lineRunes, patternRunes); idx >= 0 {
				return SearchResult{
					Found:    true,
					Line:     line,
					Col:      idx,
					MatchLen: totalLen,
					Start:    LineCol{line, idx},
					End:      LineCol{line, idx + totalLen},
				}
			}
		}
	}

	return SearchResult{Found: false}
}

// findInRunes finds the first occurrence of pattern in runes.
// Returns the index or -1 if not found.
func findInRunes(data, pattern []rune) int {
	if len(pattern) == 0 || len(pattern) > len(data) {
		return -1
	}

	for i := 0; i <= len(data)-len(pattern); i++ {
		match := true
		for j := 0; j < len(pattern); j++ {
			if data[i+j] != pattern[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// ReplaceFirst replaces the first occurrence of pattern with replacement.
// Returns true if a replacement was made, along with the position of the replacement.
func (b *Buffer) ReplaceFirst(pattern, replacement string) (bool, SearchResult) {
	result := b.ForwardSearch(pattern)
	if !result.Found {
		return false, result
	}

	start := result.Start
	end := result.End
	replacementRunes := []rune(replacement)

	if start.Line == end.Line {
		// Single line replacement
		lineRunes := []rune(b.lines[start.Line])
		b.lines[start.Line] = string(lineRunes[:start.Col]) + string(replacementRunes) + string(lineRunes[end.Col:])
		b.cursorLine = start.Line
		b.cursorCol = start.Col + len(replacementRunes)
	} else {
		// Multi-line replacement (replace entire selection across lines)
		startLineRunes := []rune(b.lines[start.Line])
		endLineRunes := []rune(b.lines[end.Line])

		// Reconstruct: everything before selection start + replacement + everything after selection end
		newLine := string(startLineRunes[:start.Col]) + string(replacementRunes) + string(endLineRunes[end.Col:])

		b.lines[start.Line] = newLine
		b.lines = append(b.lines[:start.Line], b.lines[start.Line+1:end.Line]...)
		b.lines = append(b.lines, b.lines[end.Line+1:]...)

		b.cursorLine = start.Line
		b.cursorCol = start.Col + len(replacementRunes)

		// Update result for multi-line case
		result.End = LineCol{start.Line, start.Col + len(replacementRunes)}
		result.Line = start.Line
		result.Col = start.Col
	}

	b.clearSelection()
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)
	return true, result
}

// ReplaceAll replaces all occurrences of pattern with replacement.
// Returns the number of replacements made.
func (b *Buffer) ReplaceAll(pattern, replacement string) int {
	if pattern == "" {
		return 0
	}

	count := 0
	// Reset cursor to beginning for full document search
	origLine := b.cursorLine
	origCol := b.cursorCol
	b.cursorLine = 0
	b.cursorCol = 0

	for {
		result := b.ForwardSearch(pattern)
		if !result.Found {
			break
		}

		start := result.Start
		end := result.End
		replacementRunes := []rune(replacement)

		if start.Line == end.Line {
			lineRunes := []rune(b.lines[start.Line])
			b.lines[start.Line] = string(lineRunes[:start.Col]) + string(replacementRunes) + string(lineRunes[end.Col:])
			b.cursorLine = start.Line
			b.cursorCol = start.Col + len(replacementRunes)
		} else {
			startLineRunes := []rune(b.lines[start.Line])
			endLineRunes := []rune(b.lines[end.Line])
			newLine := string(startLineRunes[:start.Col]) + string(replacementRunes) + string(endLineRunes[end.Col:])
			b.lines[start.Line] = newLine
			b.lines = append(b.lines[:start.Line], b.lines[start.Line+1:end.Line]...)
			b.lines = append(b.lines, b.lines[end.Line+1:]...)
			b.cursorLine = start.Line
			b.cursorCol = start.Col + len(replacementRunes)
		}

		b.clearSelection()
		count++
	}

	// Restore cursor position
	b.cursorLine = clamp(origLine, 0, len(b.lines)-1)
	b.cursorCol = clamp(origCol, 0, len(b.lines[b.cursorLine]))
	b.history.PushSnapshot(b.lines, b.cursorLine, b.cursorCol)

	return count
}

// FindNext finds the next occurrence of the pattern starting from the current cursor position.
// This is an alias for ForwardSearch with cursor positioning.
func (b *Buffer) FindNext(pattern string) SearchResult {
	return b.ForwardSearch(pattern)
}

// ClearSelectionAndSearch clears the current selection and finds the next occurrence.
func (b *Buffer) ClearSelectionAndSearch(pattern string) SearchResult {
	b.clearSelection()
	return b.ForwardSearch(pattern)
}

// HighlightMatches returns a map of line indices that contain matches for the pattern.
// This is useful for rendering search results with highlighting.
func (b *Buffer) HighlightMatches(pattern string) map[int][]LineCol {
	if pattern == "" {
		return make(map[int][]LineCol)
	}

	result := make(map[int][]LineCol)
	patternRunes := []rune(pattern)

	for line, lineContent := range b.lines {
		lineRunes := []rune(lineContent)
		idx := 0
		for idx < len(lineRunes) {
			matchIdx := findInRunes(lineRunes[idx:], patternRunes)
			if matchIdx < 0 {
				break
			}
			actualIdx := idx + matchIdx
			result[line] = append(result[line], LineCol{actualIdx, actualIdx + len(patternRunes)})
			idx = actualIdx + len(patternRunes)
		}
	}

	return result
}

// CountMatches returns the number of occurrences of pattern in the entire buffer.
func (b *Buffer) CountMatches(pattern string) int {
	if pattern == "" {
		return 0
	}

	count := 0
	patternRunes := []rune(pattern)

	for _, lineContent := range b.lines {
		lineRunes := []rune(lineContent)
		idx := 0
		for idx < len(lineRunes) {
			matchIdx := findInRunes(lineRunes[idx:], patternRunes)
			if matchIdx < 0 {
				break
			}
			count++
			idx += matchIdx + len(patternRunes)
		}
	}

	return count
}

// HasMatch returns true if the pattern exists anywhere in the buffer.
func (b *Buffer) HasMatch(pattern string) bool {
	return b.CountMatches(pattern) > 0
}

