package jra

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/octarect/turf/model"
)

func TestListLatestFixtures(t *testing.T) {
	client, mux := setup(t)

	var html string
	mux.HandleFunc("/JRADB/accessD.html", func(w http.ResponseWriter, r *http.Request) {
		writeShiftJIS(t, w, html)
	})

	now := time.Now()
	year := now.Year()

	tests := []struct {
		name    string
		html    string
		want    []*model.Fixture
		wantErr bool
	}{
		{
			name: "single fixture",
			html: latestFixturesPageHTML(
				latestFixturesPanelHTML("7月12日",
					latestFixturesItemHTML("pw01abc123/AA", "2回東京1日"),
				),
			),
			want: []*model.Fixture{
				{
					Course: model.CourseTokyo,
					Year:   year,
					Season: 2,
					Day:    1,
					Date:   model.Date{Time: time.Date(year, 7, 12, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01abc123/AA",
				},
			},
		},
		{
			name: "multiple fixtures across dates",
			html: latestFixturesPageHTML(
				latestFixturesPanelHTML("7月12日",
					latestFixturesItemHTML("pw01tokyo/AB", "2回東京1日"),
					latestFixturesItemHTML("pw01hanshin/CD", "3回阪神1日"),
				),
				latestFixturesPanelHTML("7月13日",
					latestFixturesItemHTML("pw01nakayama/EF", "3回中山2日"),
				),
			),
			want: []*model.Fixture{
				{
					Course: model.CourseTokyo,
					Year:   year,
					Season: 2,
					Day:    1,
					Date:   model.Date{Time: time.Date(year, 7, 12, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01tokyo/AB",
				},
				{
					Course: model.CourseHanshin,
					Year:   year,
					Season: 3,
					Day:    1,
					Date:   model.Date{Time: time.Date(year, 7, 12, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01hanshin/CD",
				},
				{
					Course: model.CourseNakayama,
					Year:   year,
					Season: 3,
					Day:    2,
					Date:   model.Date{Time: time.Date(year, 7, 13, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01nakayama/EF",
				},
			},
		},
		{
			name: "mixed horse number status excludes WIN5",
			html: latestFixturesPageHTML(`
<div class="panel no-padding no-border mt15">
  <h3 class="sub_header">12月12日（土曜）</h3>
  <div class="content">
    <div class="link_list multi div3 center">
      <div class="waku"><a onclick="return doAction('/JRADB/accessD.html', 'pw01drl00062026050320261212/5C');"><i></i>5回中山3日<span class="umaban">馬番確定</span></a></div>
    </div>
    <div class="link_list center win5">
      <div><a onclick="return doAction('/JRADB/access5.html', 'pw17hde01202612121/FF');"><img alt="ウインファイヴ" /></a></div>
    </div>
  </div>
</div>
<div class="panel no-padding no-border mt20">
  <h3 class="sub_header">12月13日（日曜）</h3>
  <div class="content">
    <div class="link_list multi div3 center">
      <div><a onclick="return doAction('/JRADB/accessD.html', 'pw01drl00062026050420261213/4A');"><i></i>5回中山4日</a></div>
    </div>
    <div class="link_list center win5">
      <div><a onclick="return doAction('/JRADB/access5.html', 'pw17hde01202612131/30');"><img alt="ウインファイヴ" /></a></div>
    </div>
  </div>
</div>`),
			want: []*model.Fixture{
				{
					Course: model.CourseNakayama,
					Year:   year,
					Season: 5,
					Day:    3,
					Date:   model.Date{Time: time.Date(year, 12, 12, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01drl00062026050320261212/5C",
				},
				{
					Course: model.CourseNakayama,
					Year:   year,
					Season: 5,
					Day:    4,
					Date:   model.Date{Time: time.Date(year, 12, 13, 0, 0, 0, 0, timeJST)},
					CNAME:  "pw01drl00062026050420261213/4A",
				},
			},
		},
		{
			name:    "unknown course",
			html:    latestFixturesPageHTML(latestFixturesPanelHTML("7月12日", latestFixturesItemHTML("pw01abc/AA", "2回樺太1日"))),
			wantErr: true,
		},
		{
			name: "empty page",
			html: latestFixturesPageHTML(),
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html = tt.html

			got, err := client.ListLatestFixtures(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, error = %v", tt.wantErr, err)
			}
			if tt.wantErr {
				return
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("ListLatestFixtures mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
