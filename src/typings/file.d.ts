declare namespace File {

	interface Info extends Common.InfoBase {
		src: string
		userId: number
		fileName: string
		method: number
		ext: string
		path?: string
		size?: number
		kind?: 'icon' | 'wallpaper'
	}


}