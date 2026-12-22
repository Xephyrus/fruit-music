package module

// ManualDefs are hand-ported handlers that replace generated stubs.
func ManualDefs() []Def {
	return []Def{
		{Name: "login_qr_key", Route: "/login/qr/key", Handle: LoginQRKey},
		{Name: "login_qr_create", Route: "/login/qr/create", Handle: LoginQRCreate},
		{Name: "login_qr_check", Route: "/login/qr/check", Handle: LoginQRCheck},
		{Name: "login_cellphone", Route: "/login/cellphone", Handle: LoginCellphone},
		{Name: "login_status", Route: "/login/status", Handle: LoginStatus},
		{Name: "song_url_v1", Route: "/song/url/v1", Handle: SongURLV1},
		{Name: "song_url_match", Route: "/song/url/match", Handle: SongURLMatch},
		{Name: "search", Route: "/search", Handle: Search},
		{Name: "lyric", Route: "/lyric", Handle: Lyric},
		{Name: "playlist_detail", Route: "/playlist/detail", Handle: PlaylistDetail},
		{Name: "personalized", Route: "/personalized", Handle: Personalized},
		{Name: "banner", Route: "/banner", Handle: Banner},
		{Name: "register_anonimous", Route: "/register/anonimous", Handle: RegisterAnonimous},
		{Name: "logout", Route: "/logout", Handle: Logout},
		{Name: "song_detail", Route: "/song/detail", Handle: SongDetail},
		{Name: "user_event", Route: "/user/event", Handle: UserEvent},
	}
}
