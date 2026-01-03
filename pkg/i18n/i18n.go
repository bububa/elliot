package i18n

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/text/language"
)

var (
	DefaultLang = language.English
	En          = language.Make("en")
	EnUS        = language.Make("en-US")
	EnUK        = language.Make("en-UK")
	Zh          = language.Make("zh")
	ZhTW        = language.Make("zh-TW")
	ZhHK        = language.Make("zh-HK")
	ZhCN        = language.Make("zh-CN")
	Ja          = language.Make("ja")
	Ko          = language.Make("ko")
	KoKR        = language.Make("ko-KR")
	KoKP        = language.Make("ko-KP")
	Fr          = language.Make("fr")
	FrFR        = language.Make("fr-FR")
	FrCA        = language.Make("fr-CA")
	FrBE        = language.Make("fr-BE")
	Pt          = language.Make("pt")
	PtPT        = language.Make("pt-PT")
	PtBR        = language.Make("pt-BR")
	Es          = language.Make("es")
	EsES        = language.Make("es-ES")
	EsMX        = language.Make("es-MX")
	EsAR        = language.Make("es-AR")
	EsCO        = language.Make("es-CO")
	Ru          = language.Make("ru")
	RuRU        = language.Make("ru-RU")
	RuUA        = language.Make("ru-UA")
	De          = language.Make("de")
	DeDE        = language.Make("de-DE")
	DeCH        = language.Make("de-CH")
	DeAT        = language.Make("de-AT")
	Ar          = language.Make("ar")
	ArSA        = language.Make("ar-SA")
	ArEG        = language.Make("ar-EG")
	ArLB        = language.Make("ar-LB")
	ArDZ        = language.Make("ar-DZ")
	Vi          = language.Make("vi")
	ViVN        = language.Make("vi-VN")
	Th          = language.Make("th")
	ThTH        = language.Make("th-TH")
)

func LanguageAlias(lang language.Tag) language.Tag {
	switch lang {
	case En, EnUS, EnUK, language.BritishEnglish, language.AmericanEnglish:
		return language.English
	case ZhTW, ZhHK:
		return language.TraditionalChinese
	case Zh, ZhCN, language.Chinese:
		return language.SimplifiedChinese
	case Ja:
		return language.Japanese
	case Ko, KoKR, KoKP:
		return language.Korean
	case Fr, FrFR, FrCA, FrBE, language.CanadianFrench:
		return language.French
	case Pt, PtPT, PtBR, language.BrazilianPortuguese, language.EuropeanPortuguese:
		return language.Portuguese
	case Es, EsES, EsMX, EsAR, EsCO, language.EuropeanSpanish, language.LatinAmericanSpanish:
		return language.Spanish
	case De, DeDE, DeCH, DeAT:
		return language.German
	case Ar, ArSA, ArEG, ArLB, ArDZ, language.ModernStandardArabic:
		return language.Arabic
	case Ru, RuRU, RuUA:
		return language.Russian
	case Vi, ViVN:
		return language.Vietnamese
	case Th, ThTH:
		return language.Thai
	}
	return lang
}

type (
	i18nCtxKey struct{}
	Pair       map[string]string
)

var chineseMatcher = language.NewMatcher([]language.Tag{
	language.MustParse("zh"),       // Generic Chinese
	language.MustParse("zh-Hans"),  // Simplified Chinese
	language.MustParse("zh-Hant"),  // Traditional Chinese
	language.MustParse("zh-CN"),    // Chinese (Mainland China)
	language.MustParse("zh-TW"),    // Chinese (Taiwan)
	language.MustParse("zh-HK"),    // Chinese (Hong Kong) - often traditional, but can vary
	language.MustParse("cmn"),      // Mandarin Chinese
	language.MustParse("cmn-Hans"), // Mandarin, Simplified
	language.MustParse("cmn-Hant"), // Mandarin, Traditional
})

var englishMatcher = language.NewMatcher([]language.Tag{
	language.MustParse("en"),      // Generic Chinese
	language.MustParse("en-US"),   // Simplified Chinese
	language.MustParse("en-GB"),   // Traditional Chinese
	language.MustParse("en-AU"),   // Chinese (Mainland China)
	language.MustParse("en-Latn"), // Chinese (Taiwan)
})

var japaneseMatcher = language.NewMatcher([]language.Tag{
	language.MustParse("ja"),
	language.MustParse("ja-JP"),
	language.MustParse("ja-JP-u-ca-japanese"),
	language.MustParse("ja-US"),
})

// MsgFromContext get localizer message
func MsgFromContext(ctx context.Context, tag string, args ...any) string {
	ret, ok := ctx.Value(i18nCtxKey{}).(*userI18n)
	if !ok {
		return tag
	}
	return ret.GetMsg(tag, args...)
}

func LanguageFromContext(ctx context.Context) language.Tag {
	ret, ok := ctx.Value(i18nCtxKey{}).(*userI18n)
	if ok {
		return ret.userLang
	}
	return DefaultLang
}

func IsChinese(tag language.Tag) bool {
	matchTag, _, confidence := chineseMatcher.Match(tag)
	return confidence > language.Low && matchTag == language.Chinese
}

func IsEnglish(tag language.Tag) bool {
	matchTag, _, confidence := englishMatcher.Match(tag)
	return confidence > language.Low && matchTag == language.English
}

func IsJapanese(tag language.Tag) bool {
	matchTag, _, confidence := japaneseMatcher.Match(tag)
	return confidence > language.Low && matchTag == language.Japanese
}

type I18n struct {
	defaultLang  language.Tag
	supportLangs []language.Tag
	messages     map[language.Tag]Pair
}

func (l *I18n) MatchUserLang(acceptStr string) language.Tag {
	acceptLangs, _, err := language.ParseAcceptLanguage(acceptStr)
	if err != nil {
		return l.defaultLang
	}

	for _, acceptLang := range acceptLangs {
		for _, supportLang := range l.supportLangs {
			if strings.HasPrefix(supportLang.String(), acceptLang.String()) {
				return LanguageAlias(supportLang)
			}
		}
	}

	return l.defaultLang
}

func (l *I18n) UserI18n(acceptStr string) *userI18n {
	userLang := l.MatchUserLang(acceptStr)

	return &userI18n{
		l,
		userLang,
	}
}

func (l *I18n) UseLang(tag language.Tag) *userI18n {
	return &userI18n{
		l,
		LanguageAlias(tag),
	}
}

func New(data map[language.Tag]Pair) *I18n {
	var supportLangs []language.Tag
	for lang := range data {
		supportLangs = append(supportLangs, lang)
	}

	return &I18n{DefaultLang, supportLangs, data}
}

type userI18n struct {
	l        *I18n
	userLang language.Tag
}

func (u *userI18n) GetMsg(tag string, args ...any) (msg string) {
	if u.l == nil {
		return tag
	}

	if s, ok := u.l.messages[u.userLang][tag]; ok {
		msg = s
	} else {
		msg = u.l.messages[u.l.defaultLang][tag]
	}
	if msg == "" {
		msg = tag
	}
	if len(msg) > 0 && len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}

	return msg
}

func (u *userI18n) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, i18nCtxKey{}, u)
}
