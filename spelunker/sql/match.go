package sql

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
)

// searchCondition returns the full-text search condition for the `search` table, and the value of its one
// placeholder, matching records which contain every term in 'query'.
func (s *SQLSpelunker) searchCondition(query string) (string, string) {

	if s.engine != "mysql" {
		return fmt.Sprintf("%s.names_all MATCH ?", tables.SEARCH_TABLE_NAME), quoteSearchTerms(query)
	}

	// The column list must be the same as that of the FULLTEXT index
	columns := []string{"name", "names_all", "names_preferred", "names_variant", "names_colloquial"}

	for i, c := range columns {
		columns[i] = fmt.Sprintf("%s.%s", tables.SEARCH_TABLE_NAME, c)
	}

	condition := fmt.Sprintf("MATCH(%s) AGAINST (? IN BOOLEAN MODE)", strings.Join(columns, ", "))
	return condition, booleanSearchTerms(query)
}

// searchJoin returns the condition joining the `search` table to the `spr` table.
func (s *SQLSpelunker) searchJoin() string {

	// MySQL has no INTEGER cast and both ID columns are strings there
	if s.engine == "mysql" {
		return fmt.Sprintf("%s.id = %s.id", tables.SEARCH_TABLE_NAME, tables.SPR_TABLE_NAME)
	}

	return fmt.Sprintf("%s.id = CAST(%s.id AS INTEGER)", tables.SEARCH_TABLE_NAME, tables.SPR_TABLE_NAME)
}

// mysql_stopwords are the words, of at least mysql_min_word_length characters, in the default InnoDB stopword list.
var mysql_stopwords = []string{
	"about", "are", "com", "for", "from", "how", "that", "the", "this", "und", "was", "what", "when", "where", "who", "will", "with", "www",
}

// mysql_min_word_length is the default value of innodb_ft_min_token_size.
const mysql_min_word_length = 3

// booleanSearchTerms is the MySQL "boolean mode" equivalent of quoteSearchTerms: every word is required,
// punctuation is not parsed as query syntax and a trailing "*" still performs a prefix match. Unlike FTS5
// words are not required to be adjacent, and short words and stopwords are ignored because they are not indexed.
func booleanSearchTerms(query string) string {

	required := make([]string, 0)

	for _, t := range strings.Fields(query) {

		words := strings.FieldsFunc(t, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) && r != '_'
		})

		for i, w := range words {

			// Prefixes are matched even if they are short or a stopword
			if i == len(words)-1 && strings.HasSuffix(t, "*") {
				required = append(required, "+"+w+"*")
				continue
			}

			if utf8.RuneCountInString(w) < mysql_min_word_length || slices.Contains(mysql_stopwords, strings.ToLower(w)) {
				continue
			}

			required = append(required, "+"+w)
		}
	}

	return strings.Join(required, " ")
}
