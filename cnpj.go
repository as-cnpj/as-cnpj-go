package ascnpj

import (
	"errors"
	"strings"
)

const (
	CNPJLength     = 14
	CNPJBaseLength = 12
	MaxInputLength = 18
)

var (
	ErrInputMustBeString        = errors.New("a entrada deve ser uma string")
	ErrInputMustBeASCII         = errors.New("a entrada deve conter apenas caracteres ASCII imprimiveis")
	ErrBaseMustBeString         = errors.New("a base do CNPJ deve ser uma string")
	ErrBaseMustHave12Characters = errors.New("a base do CNPJ deve conter exatamente 12 caracteres alfanumericos")
	ErrCNPJInvalid              = errors.New("cnpj invalido")
	ErrBatchInputMustBeSlice    = errors.New("a entrada em lote deve ser uma lista")
)

type ValidationReason string

const (
	ReasonValid               ValidationReason = "VALID"
	ReasonInvalidType         ValidationReason = "INVALID_TYPE"
	ReasonInvalidLength       ValidationReason = "INVALID_LENGTH"
	ReasonInvalidASCII        ValidationReason = "INVALID_ASCII"
	ReasonInvalidStrictFormat ValidationReason = "INVALID_STRICT_FORMAT"
	ReasonInvalidBase         ValidationReason = "INVALID_BASE"
	ReasonTrivialRepetition   ValidationReason = "TRIVIAL_REPETITION"
	ReasonInvalidCheckDigit   ValidationReason = "INVALID_CHECK_DIGIT"
)

type ValidationOptions struct {
	Strict bool
}

func DefaultOptions() ValidationOptions {
	return ValidationOptions{Strict: false}
}

func Strict() ValidationOptions {
	return ValidationOptions{Strict: true}
}

type ValidationItem struct {
	Index       int              `json:"index"`
	Input       any              `json:"input"`
	Normalized  *string          `json:"normalized"`
	Formatted   *string          `json:"formatted"`
	Valid       bool             `json:"valid"`
	StrictValid bool             `json:"strictValid"`
	Reason      ValidationReason `json:"reason"`
}

type BatchSummary struct {
	Total   int                       `json:"total"`
	Valid   int                       `json:"valid"`
	Invalid int                       `json:"invalid"`
	Reasons map[ValidationReason]int  `json:"reasons"`
}

type BatchValidationResult struct {
	Items   []ValidationItem `json:"items"`
	Summary BatchSummary     `json:"summary"`
}

var firstDigitWeights = []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
var secondDigitWeights = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

func Normalize(value string) (string, error) {
	return NormalizeCNPJ(value)
}

func NormalizeCNPJ(value string) (string, error) {
	if !isASCIIPrintable(value) {
		return "", ErrInputMustBeASCII
	}

	return sanitize(value), nil
}

func CalculateCheckDigits(base12 string) (string, error) {
	return CalculateCNPJCheckDigits(base12)
}

func CalculateCNPJCheckDigits(base12 string) (string, error) {
	if !isASCIIPrintable(base12) {
		return "", ErrInputMustBeASCII
	}

	normalizedBase := sanitize(base12)
	if !matchesBase(normalizedBase) {
		return "", ErrBaseMustHave12Characters
	}

	firstDigit := calculateDigit(normalizedBase, firstDigitWeights)
	secondDigit := calculateDigit(normalizedBase+string(rune('0'+firstDigit)), secondDigitWeights)

	return string(rune('0'+firstDigit)) + string(rune('0'+secondDigit)), nil
}

func IsValid(value string, options ...ValidationOptions) bool {
	return IsValidCNPJ(value, options...)
}

func IsValidCNPJ(value string, options ...ValidationOptions) bool {
	item := analyze(value, resolveOptions(options))
	return item.Valid
}

func Format(value string, options ...ValidationOptions) *string {
	return FormatCNPJ(value, options...)
}

func FormatCNPJ(value string, options ...ValidationOptions) *string {
	item := analyze(value, resolveOptions(options))
	if !item.Valid {
		return nil
	}

	return item.Formatted
}

func AssertValid(value string, options ...ValidationOptions) (string, error) {
	return AssertValidCNPJ(value, options...)
}

func AssertValidCNPJ(value string, options ...ValidationOptions) (string, error) {
	item := analyze(value, resolveOptions(options))
	if !item.Valid || item.Normalized == nil {
		return "", ErrCNPJInvalid
	}

	return *item.Normalized, nil
}

func ValidateMany(values []any, options ...ValidationOptions) (*BatchValidationResult, error) {
	return ValidateManyCNPJ(values, options...)
}

func ValidateManyCNPJ(values []any, options ...ValidationOptions) (*BatchValidationResult, error) {
	if values == nil {
		return nil, ErrBatchInputMustBeSlice
	}

	opts := resolveOptions(options)
	items := make([]ValidationItem, 0, len(values))
	reasons := make(map[ValidationReason]int)
	validCount := 0
	invalidCount := 0

	for index, value := range values {
		item := analyze(value, opts)
		item.Index = index
		items = append(items, item)

		if item.Valid {
			validCount++
		} else {
			invalidCount++
			reasons[item.Reason]++
		}
	}

	return &BatchValidationResult{
		Items: items,
		Summary: BatchSummary{
			Total:   len(items),
			Valid:   validCount,
			Invalid: invalidCount,
			Reasons: reasons,
		},
	}, nil
}

func analyze(input any, options ValidationOptions) ValidationItem {
	value, ok := input.(string)
	if !ok {
		return invalidItem(input, ReasonInvalidType)
	}

	if len(value) > MaxInputLength {
		return invalidItem(input, ReasonInvalidLength)
	}

	if !isASCIIPrintable(value) {
		return invalidItem(input, ReasonInvalidASCII)
	}

	normalized := sanitize(value)
	uppercase := strings.ToUpper(value)

	if options.Strict && !isStrictFormat(uppercase) {
		return invalidItem(input, ReasonInvalidStrictFormat)
	}

	if len(normalized) != CNPJLength {
		return invalidItem(input, ReasonInvalidLength)
	}

	base := normalized[:CNPJBaseLength]
	digits := normalized[CNPJBaseLength:]

	if !matchesBase(base) || !matchesDigits(digits) {
		return invalidItem(input, ReasonInvalidBase)
	}

	if isTrivialRepetition(normalized) {
		return invalidItem(input, ReasonTrivialRepetition)
	}

	expectedDigits, err := CalculateCNPJCheckDigits(base)
	if err != nil || normalized != base+expectedDigits {
		return invalidItem(input, ReasonInvalidCheckDigit)
	}

	formatted := formatNormalized(normalized)
	return ValidationItem{
		Index:       -1,
		Input:       input,
		Normalized:  ptr(normalized),
		Formatted:   ptr(formatted),
		Valid:       true,
		StrictValid: isStrictFormat(uppercase),
		Reason:      ReasonValid,
	}
}

func invalidItem(input any, reason ValidationReason) ValidationItem {
	return ValidationItem{
		Index:       -1,
		Input:       input,
		Normalized:  nil,
		Formatted:   nil,
		Valid:       false,
		StrictValid: false,
		Reason:      reason,
	}
}

func resolveOptions(options []ValidationOptions) ValidationOptions {
	if len(options) == 0 {
		return DefaultOptions()
	}

	return options[0]
}

func sanitize(value string) string {
	uppercase := strings.ToUpper(value)
	var builder strings.Builder
	builder.Grow(len(uppercase))

	for _, current := range uppercase {
		if (current >= 'A' && current <= 'Z') || (current >= '0' && current <= '9') {
			builder.WriteRune(current)
		}
	}

	return builder.String()
}

func isASCIIPrintable(value string) bool {
	for _, current := range value {
		if current < 32 || current > 126 {
			return false
		}
	}

	return true
}

func isStrictFormat(value string) bool {
	return matchesPlain(value) || matchesMasked(value)
}

func matchesPlain(value string) bool {
	if len(value) != CNPJLength {
		return false
	}

	for index, current := range value {
		if index >= CNPJBaseLength {
			if current < '0' || current > '9' {
				return false
			}
			continue
		}

		if !isAlphaNumeric(current) {
			return false
		}
	}

	return true
}

func matchesMasked(value string) bool {
	if len(value) != 18 {
		return false
	}

	template := []struct {
		index int
		r     rune
	}{
		{2, '.'},
		{6, '.'},
		{10, '/'},
		{15, '-'},
	}

	runes := []rune(value)

	for _, item := range template {
		if runes[item.index] != item.r {
			return false
		}
	}

	for index, current := range runes {
		switch index {
		case 2, 6, 10, 15:
			continue
		case 16, 17:
			if current < '0' || current > '9' {
				return false
			}
		default:
			if !isAlphaNumeric(current) {
				return false
			}
		}
	}

	return true
}

func matchesBase(value string) bool {
	if len(value) != CNPJBaseLength {
		return false
	}

	for _, current := range value {
		if !isAlphaNumeric(current) {
			return false
		}
	}

	return true
}

func matchesDigits(value string) bool {
	if len(value) != 2 {
		return false
	}

	for _, current := range value {
		if current < '0' || current > '9' {
			return false
		}
	}

	return true
}

func isTrivialRepetition(value string) bool {
	if len(value) != CNPJLength {
		return false
	}

	first := rune(value[0])
	for _, current := range value {
		if current != first {
			return false
		}
	}

	return true
}

func isAlphaNumeric(value rune) bool {
	return (value >= 'A' && value <= 'Z') || (value >= '0' && value <= '9')
}

func charToValue(value byte) int {
	return int(value - '0')
}

func calculateDigit(value string, weights []int) int {
	total := 0

	for index := 0; index < len(weights); index++ {
		total += charToValue(value[index]) * weights[index]
	}

	remainder := total % 11
	if remainder < 2 {
		return 0
	}

	return 11 - remainder
}

func formatNormalized(normalized string) string {
	return normalized[0:2] + "." +
		normalized[2:5] + "." +
		normalized[5:8] + "/" +
		normalized[8:12] + "-" +
		normalized[12:14]
}

func ptr(value string) *string {
	return &value
}

