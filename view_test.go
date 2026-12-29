package main

import ("testing";"strings")

func TestViewStates(t *testing.T) {
	tests := []struct {
		name, game, reg, morph               string
		valid, allowed, siteOK, has, archive bool
		action, tone                         string
	}{
		{"ready", "71586", "71586", "1.5.383", true, true, true, true, false, "launch", "ready"},
		{"manual ready", "71586", "71586", "1.5.383", true, true, false, false, false, "launch", "ready"},
		{"actual screenshot", "71586", "71423", "1.5.357", false, false, true, false, false, "refresh", "wait"},
		{"site offline", "71586", "71423", "1.5.357", true, false, false, false, false, "refresh", "neutral"},
		{"site has update", "71586", "71423", "1.5.357", true, false, true, true, false, "site", "update"},
		{"download found", "71586", "71423", "1.5.357", false, false, true, true, true, "found", "update"},
		{"files changed", "71586", "71586", "1.5.383", false, false, true, true, false, "site", "error"},
		{"first run", "71586", "", "", false, false, true, true, false, "site", "update"},
		{"no wow", "", "", "", false, false, false, false, false, "wow", "error"},
	}
	for _, x := range tests {
		t.Run(x.name, func(t *testing.T) {
			v := viewFor(x.game, x.reg, x.morph, x.valid, x.allowed, x.siteOK, x.has, x.archive)
			if v.Action != x.action || v.Tone != x.tone {
				t.Fatal(v)
			}
			if v.Action == "launch" && (v.Site || v.Discord || v.ManualFile) {
				t.Fatal("ready must not have extra actions")
			}
		})
	}
}

func TestReadyWithNewDownload(t *testing.T) {
	v := viewFor("71586", "71586", "1.5.388", true, true, true, true, true)
	if v.Action != "found" {
		t.Fatal(v)
	}
}

func TestRecoveryOffersBothSources(t *testing.T) {
	for _, v := range []View{
		viewFor("71586", "71586", "1.5.388", false, false, true, true, false),
		viewFor("71586", "", "", false, false, true, true, false),
		viewFor("71586", "71423", "1.5.357", false, false, false, false, false),
		viewFor("71586", "71423", "1.5.357", false, false, true, false, true),
	} {
		if !v.ManualFile {
			t.Fatalf("manual link and ZIP must remain available: %+v", v)
		}
	}
}

func TestNeutralStatusTitles(t *testing.T) {
	tests := []struct {
		name, game, reg, morph string
		valid, allowed, siteOK, has, archive bool
		want string
	}{
		{"missing game", "", "", "", false, false, false, false, false, "Игра не найдена"},
		{"missing morph", "71586", "", "", false, false, true, true, false, "iMorph не установлен"},
		{"repair", "71586", "71586", "1.5.388", false, false, true, true, false, "Требуется восстановление"},
		{"waiting", "71586", "71423", "1.5.388", true, false, true, false, false, "Ожидается обновление"},
		{"offline", "71586", "71423", "1.5.388", true, false, false, false, false, "Версия iMorph устарела"},
		{"ready", "71586", "71586", "1.5.388", true, true, true, true, false, "Готов к запуску"},
	}
	for _, x := range tests {
		t.Run(x.name, func(t *testing.T) {
			v := viewFor(x.game, x.reg, x.morph, x.valid, x.allowed, x.siteOK, x.has, x.archive)
			if v.Title != x.want {
				t.Fatalf("got %q, want %q", v.Title, x.want)
			}
		})
	}
}

func TestGameRunStates(t *testing.T) {
	for _,x:=range []struct{paths []string; verified,ready bool; title string}{
		{nil,false,false,"Не удалось определить клиент"},
		{nil,true,false,"Ожидание запуска игры"},
		{[]string{"wow.exe"},true,true,"Готов к запуску"},
		{[]string{"other.exe"},true,false,"Выбранный клиент не запущен"},
		{[]string{"wow.exe","wow.exe"},true,false,"Запущено несколько клиентов"},
		{[]string{"wow.exe","other.exe"},true,false,"Запущено несколько клиентов"},
	}{
		v:=classifyGamePaths(x.paths,"wow.exe",x.verified)
		if v.Ready!=x.ready || v.Title!=x.title { t.Fatalf("%+v => %+v",x,v) }
	}
}

func TestOfflineLocalState(t *testing.T){
	v:=viewFor("71586","","",false,false,false,false,false)
	if v.Title!="iMorph не установлен"||v.Action!="refresh"||!v.ManualFile{t.Fatal(v)}
	for _,x:=range []struct{g,r,m string;valid,allowed bool;want string}{
		{"1","","",false,false,"Не установлен"},{"2","1","1.5.3",true,false,"Устарел"},{"1","1","1.5.3",false,false,"Файлы не проверены"},{"1","1","1.5.3",true,false,"Не подтверждён"},{"1","1","1.5.3",true,true,"Совместим"},
	}{if got:=localMorphState(x.g,x.r,x.m,x.valid,x.allowed);got!=x.want{t.Fatal(got,x.want)}}
}

func TestOtherClientLabel(t *testing.T){v:=classifyGamePaths([]string{"other.exe"},"wow.exe",true);if v.Ready||v.Label!="Не запущен · другой клиент"{t.Fatal(v)}}

func TestRetryLabelsDistinguishSiteFailureFromWaiting(t *testing.T){
	if v:=viewFor("1","1","1.5.395",true,false,false,false,false);v.Button!="Повторить проверку сайта"||v.Title!="Совместимость не подтверждена"{t.Fatal(v)}
	if v:=viewFor("2","1","1.5.395",true,false,true,false,false);v.Button!="Проверить наличие версии"{t.Fatal(v)}
}

func TestUpdateSummary(t *testing.T){
	for _,x:=range []struct{action,game,morph string;ok,has bool;want string}{
		{"launch","1","2",true,true,"Не требуется"},{"launch","1","2",false,false,"Не удалось проверить"},
		{"download","1","",true,true,"Доступна установка"},{"download","1","2",true,true,"Доступно"},
		{"manualLink","1","2",true,true,"Нужна ссылка на архив"},{"refresh","1","2",true,false,"Ожидается новая версия"},
		{"wow","","",false,false,"Сборка не определена"},
	}{if got,_:=updateSummary(x.action,x.game,x.morph,x.ok,x.has);got!=x.want{t.Fatal(x,got)}}
}

func TestReusedEditionView(t *testing.T){
	v:=reusedEditionView(View{Action:"launch",Tone:"ready"},"Menu","Base")
	if v.Action!="launch"||v.Button!="Запустить Menu"||v.Tone!="ready"{t.Fatal(v)}
	v=reusedEditionView(View{Action:"addon",Tone:"update"},"Net","Base")
	if v.Action!="addon"||v.Body!="Net уже установлен. Все необходимые файлы скачаны."{t.Fatal(v)}
	v=reusedEditionView(View{Action:"details",Tone:"error"},"Menu","Base")
	if v.Action!="details"||v.Tone!="error"{t.Fatal(v)}
}

func TestLaunchPresence(t *testing.T){
	ready:=gameRunView{"Запущен","Готов к запуску",true}
	closed:=gameRunView{"Не запущен","Ожидание запуска игры",false}
	loaded:=launchPresenceView(ready,"loaded","Проверено","Запустить Menu","Menu · совместим")
	if loaded.Enabled||loaded.Button!="iMorph запущен"||loaded.Morph!="Загружен"{t.Fatal(loaded)}
	fresh:=launchPresenceView(ready,"not-listed","Проверено","Запустить Menu","Menu · совместим")
	if !fresh.Enabled||fresh.Button!="Запустить Menu"||fresh.Morph!="Menu · совместим"{t.Fatal(fresh)}
	unknown:=launchPresenceView(ready,"unknown","Проверено","Запустить Menu","Menu · совместим")
	if !unknown.Enabled||!unknown.MorphWarning||unknown.Morph!="Запуск не проверен"{t.Fatal(unknown)}
	stopped:=launchPresenceView(closed,"loaded","Проверено","Запустить Menu","Menu · совместим")
	if stopped.Enabled||stopped.Title!=closed.Title||stopped.Morph!="Menu · совместим"{t.Fatal(stopped)}
}

func TestPreparationPresence(t *testing.T){
	for _,x:=range []struct{ok bool; running int; enabled bool; title string}{
		{true,0,true,"Требуется подготовка iMorph"},
		{true,1,false,"Ожидание закрытия игры"},
		{true,2,false,"Ожидание закрытия игры"},
		{false,0,false,"Не удалось проверить запуск игры"},
	}{
		v,enabled:=preparationPresenceView(x.ok,x.running,"")
		if enabled!=x.enabled||v.Title!=x.title||v.Button!="Подготовить iMorph"||v.Action!="addon"{t.Fatal(x,v,enabled)}
	}
	v:=reusedEditionView(addonPreparationView(),"Menu","Base")
	if v.Button!="Подготовить iMorph"{t.Fatal(v)}
	if ready,enabled:=preparationPresenceView(true,0,v.Body);!enabled||ready.Body!=v.Body{t.Fatal(ready)}
}

func TestDetailsSummaryClearAndTruthful(t *testing.T){
	d:=detailsSummary{Game:"Retail / Midnight",Build:"12.1.7.71586",Selected:"Base",Effective:"Menu",Installed:"1.5.395",Latest:"1.5.395",Source:"imorph.dev",Count:4,Valid:true,Compatible:true,AddonKnown:true,SiteOK:true,Action:"launch"}
	s:=d.text()
	for _,want:=range []string{"Menu (выбран Base)","Проверено 4 из 4","Состояние iMorph: Готов","Источник обновлений: imorph.dev"}{if !strings.Contains(s,want){t.Fatal(want,s)}}
	for _,bad:=range []string{"SHA-256","Фон:","Папка:"}{if strings.Contains(s,bad){t.Fatal(bad,s)}}
	d.Valid=false;d.Compatible=false;d.AddonKnown=false;d.AddonNeedsWork=true
	if s=d.text();strings.Contains(s,"4 из 4")||!strings.Contains(s,"Требуется восстановление"){t.Fatal(s)}
	d=detailsSummary{}
	if s=d.text();!strings.Contains(s,"Нет данных")||strings.Contains(s,"0 из 0"){t.Fatal(s)}
}
func TestDetailsReleaseLabel(t *testing.T){
	r:=[]Release{{Game:"1",Morph:"2"},{Game:"3",Morph:"4"}}
	if detailsReleaseLabel("1",r,true)!="2"||detailsReleaseLabel("5",r,true)!="Не опубликована"||detailsReleaseLabel("1",r,false)!="Не удалось проверить"{t.Fatal("incorrect release summary")}
}

func TestDetailsStatusMatrix(t *testing.T){
	base:=detailsSummary{Game:"Retail",Build:"12.1.7.71586",Installed:"1.5.395",Latest:"1.5.395",Count:4,Valid:true,Compatible:true,AddonKnown:true,SiteOK:true,Action:"launch"}
	for _,x:=range []struct{name,title,tone string;change func(*detailsSummary)}{
		{"ready","Версия совместима","ready",func(d *detailsSummary){}},
		{"update","Доступно обновление","update",func(d *detailsSummary){d.Compatible=false;d.Latest="1.5.396";d.Action="download"}},
		{"offline","Проверка не завершена","wait",func(d *detailsSummary){d.Compatible=false;d.SiteOK=false;d.Action="refresh"}},
		{"manual offline","Совместимость подтверждена","wait",func(d *detailsSummary){d.SiteOK=false}},
		{"damaged","Требуется восстановление","error",func(d *detailsSummary){d.Compatible=false;d.Valid=false}},
		{"prepare","Требуется подготовка iMorph","update",func(d *detailsSummary){d.AddonNeedsWork=true;d.Action="addon"}},
		{"addon error","Не удалось подготовить iMorph","error",func(d *detailsSummary){d.AddonError=true;d.Action="details"}},
		{"unpublished","Ожидается обновление","wait",func(d *detailsSummary){d.Compatible=false;d.Latest="Не опубликована"}},
		{"archive","Найден архив обновления","update",func(d *detailsSummary){d.Action="found"}},
		{"same version unverified","Совместимость не подтверждена","wait",func(d *detailsSummary){d.Compatible=false;d.Action="download"}},
		{"not installed","iMorph не установлен","wait",func(d *detailsSummary){d.Installed="";d.Count=0;d.Compatible=false}},
		{"missing game","Игра не найдена","wait",func(d *detailsSummary){d.Build="";d.Compatible=false}},
	}{
		d:=base;x.change(&d)
		if got:=d.status();got.Title!=x.title||got.Tone!=x.tone{t.Fatal(x.name,got)}
	}
}

func TestDetailsReadinessDoesNotHideDamagedFiles(t *testing.T){
	d:=detailsSummary{Installed:"1.5.395",Count:4,AddonNeedsWork:true}
	if label,tone:=d.readiness();label!="Нужно восстановление"||tone!="error"{t.Fatal(label,tone)}
	d.Count=0
	if label,tone:=d.readiness();label!="Нужна проверка"||tone!="wait"{t.Fatal(label,tone)}
}
