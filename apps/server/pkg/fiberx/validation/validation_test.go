package validation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
)

func validMember() models.Member {
	return models.Member{Slug: "miki", Name: "紬華ミキ"}
}

func TestMemberIsNormalizedBeforeValidation(t *testing.T) {
	m := models.Member{
		Slug: " miki ", Name: " 紬華ミキ ", Color: " #E72323 ",
		Details: []models.MemberDetail{{Label: " 誕生日 ", Value: " 6月7日 "}, {}, {Label: "FAタグ", Value: "#miki_art"}},
		Links: []models.MemberLink{
			{Kind: "youtube", URL: " https://www.youtube.com/@mikichandesu "},
			{Kind: "booth", URL: ""},
			{Kind: "other", Label: "ライドリ", URL: "https://raidori.com/@mikichanLV1"},
		},
	}
	require.NoError(t, validation.New().Validate(&m))

	assert.Equal(t, "miki", m.Slug)
	assert.Equal(t, "紬華ミキ", m.Name)
	assert.Equal(t, "#E72323", m.Color)
	assert.Equal(t, []models.MemberDetail{{Label: "誕生日", Value: "6月7日"}, {Label: "FAタグ", Value: "#miki_art"}}, m.Details, "空の行は捨てる")
	assert.Equal(t, []models.MemberLink{
		{Kind: "youtube", URL: "https://www.youtube.com/@mikichandesu"},
		{Kind: "other", Label: "ライドリ", URL: "https://raidori.com/@mikichanLV1"},
	}, m.Links, "URL のないリンクは捨てる")
}

func TestMemberWithoutDetailsOrLinksGetsEmptyLists(t *testing.T) {
	m := validMember()
	require.NoError(t, validation.New().Validate(&m))
	assert.NotNil(t, m.Details, "API が null ではなく [] を返すように")
	assert.NotNil(t, m.Links)
}

func TestMemberValidation(t *testing.T) {
	tests := map[string]struct {
		breakIt func(*models.Member)
		field   string
		reason  string
	}{
		"empty slug":             {func(m *models.Member) { m.Slug = "" }, "slug", "required"},
		"slug with upper case":   {func(m *models.Member) { m.Slug = "Miki" }, "slug", "slug"},
		"slug with a slash":      {func(m *models.Member) { m.Slug = "a/b" }, "slug", "slug"},
		"slug ending in hyphen":  {func(m *models.Member) { m.Slug = "miki-" }, "slug", "slug"},
		"blank name":             {func(m *models.Member) { m.Name = "  " }, "name", "required"},
		"color without hash":     {func(m *models.Member) { m.Color = "E72323" }, "color", "color"},
		"short color":            {func(m *models.Member) { m.Color = "#fff" }, "color", "color"},
		"color name":             {func(m *models.Member) { m.Color = "red" }, "color", "color"},
		"javascript link":        {func(m *models.Member) { m.Links = []models.MemberLink{{Kind: "other", URL: "javascript:alert(1)"}} }, "url", "http_url"},
		"link without a host":    {func(m *models.Member) { m.Links = []models.MemberLink{{Kind: "x", URL: "https://"}} }, "url", "http_url"},
		"link with unknown kind": {func(m *models.Member) { m.Links = []models.MemberLink{{Kind: "tiktok", URL: "https://example.com"}} }, "kind", "oneof=youtube x raidori booth other"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := validMember()
			tt.breakIt(&m)
			var valErr *validation.Error
			require.ErrorAs(t, validation.New().Validate(&m), &valErr)
			assert.Equal(t, tt.reason, valErr.Fields[tt.field], "fields = %v", valErr.Fields)
		})
	}
}

func TestSlugAndColor(t *testing.T) {
	for _, ok := range []string{"miki", "suu-tenka", "a1-b2-c3"} {
		assert.True(t, validation.IsSlug(ok), ok)
	}
	for _, ng := range []string{"", "-miki", "miki--x", "みき", "a b"} {
		assert.False(t, validation.IsSlug(ng), ng)
	}
	assert.True(t, validation.IsColor("#e0453a"))
	assert.False(t, validation.IsColor("#e0453"))
}
