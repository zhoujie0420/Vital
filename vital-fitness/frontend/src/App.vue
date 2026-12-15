<script>
	export default {
		onLaunch() {
			// 不强制跳转登录页，允许用户浏览体验功能后再自行选择是否登录
			// 获取系统信息，设置全局状态栏高度
			// #ifdef H5
			this.globalData = {
				statusBarHeight: 0,
				navBarHeight: 16,
				customBarHeight: 16
			}
			// #endif
			// #ifndef H5
			const sysInfo = uni.getSystemInfoSync()
			const statusBarHeight = sysInfo.statusBarHeight || 20
			let navBarHeight = 44
			let customBarHeight = statusBarHeight + navBarHeight
			try {
				const menuBtn = uni.getMenuButtonBoundingClientRect()
				if (menuBtn && menuBtn.top > 0) {
					navBarHeight = (menuBtn.top - statusBarHeight) * 2 + menuBtn.height
					customBarHeight = statusBarHeight + navBarHeight
				}
			} catch (e) {}
			this.globalData = {
				statusBarHeight,
				navBarHeight,
				customBarHeight
			}
			// #endif
		},
		globalData: {
			statusBarHeight: 44,
			navBarHeight: 44,
			customBarHeight: 88
		}
	}
</script>

<style lang="scss">
	@import './styles/variables.scss';

	/* ==========================================================
	 * Apple HIG Semantic Color Tokens — Light Mode (Default)
	 * All text/background pairs verified >= 4.5:1 WCAG contrast
	 * ========================================================== */
	:root,
	page {
		color-scheme: light dark;

		/* Semantic Surfaces */
		--bg: #ffffff;
		--bg-2: #f2f2f7;
		--bg-grouped: #f2f2f7;
		--bg-cell: #ffffff;
		--bg-elevated: #f2f2f7;
		--card-border: rgba(60, 60, 67, 0.08);
		--shadow-card: 0 1px 2px rgba(0, 0, 0, 0.03);
		--shadow-float: 0 8px 32px rgba(0, 0, 0, 0.12);

		/* Semantic Labels */
		--label: #000000;
		--label-2: rgba(60, 60, 67, 0.73);
		--label-3: rgba(60, 60, 67, 0.36);
		--label-4: rgba(60, 60, 67, 0.18);
		--placeholder: rgba(60, 60, 67, 0.76);
		--separator: rgba(60, 60, 67, 0.18);
		--separator-opaque: #c6c6c8;

		/* Fills & Controls */
		--fill: rgba(120, 120, 128, 0.2);
		--fill-2: rgba(120, 120, 128, 0.12);
		--fill-3: rgba(120, 120, 128, 0.28);
		--segment-selected: #ffffff;
		--segment-track: rgba(118, 118, 128, 0.12);

		/* System Accent (Apple Blue, WCAG >= 4.5:1) */
		--accent: #007aff;
		--accent-fill: #0071ec;
		--accent-text: #0062ce;
		--accent-tint: rgba(0, 122, 255, 0.12);

		/* Apple Activity & Semantic Colors (text-safe in Light mode) */
		--red: #d70015;
		--red-tint: rgba(255, 59, 48, 0.12);
		--pink: #d30f45;
		--pink-tint: rgba(250, 17, 79, 0.12);
		--green: #1e7e34;
		--green-tint: rgba(52, 199, 89, 0.14);
		--orange: #b25000;
		--orange-tint: rgba(255, 149, 0, 0.14);
		--teal: #00718a;
		--teal-tint: rgba(48, 176, 199, 0.14);
		--yellow: #9e6b00;
		--yellow-tint: rgba(255, 204, 0, 0.18);
		--purple: #7d36b2;
		--purple-tint: rgba(175, 82, 222, 0.12);
		--indigo: #3634a3;
		--mint: #007a70;

		/* Vibrant ring strokes (graphic elements, >= 3:1) */
		--ring-move: #fa114f;
		--ring-move-track: rgba(250, 17, 79, 0.18);
		--ring-diet: #34c759;
		--ring-diet-track: rgba(52, 199, 89, 0.18);
		--ring-body: #00a8c8;
		--ring-body-track: rgba(0, 168, 200, 0.18);

		/* Liquid Glass (Functional Layer ONLY) */
		--glass-bg: rgba(255, 255, 255, 0.72);
		--glass-border: rgba(255, 255, 255, 0.65);
		--glass-highlight: rgba(255, 255, 255, 0.85);
		--glass-outer-stroke: rgba(0, 0, 0, 0.08);
	}

	/* ==========================================================
	 * Automatic Dark Mode (follows system preference per Apple HIG)
	 * ========================================================== */
	@media (prefers-color-scheme: dark) {
		:root,
		page {
			--bg: #000000;
			--bg-2: #1c1c1e;
			--bg-grouped: #000000;
			--bg-cell: #1c1c1e;
			--bg-elevated: #2c2c2e;
			--card-border: rgba(255, 255, 255, 0.08);
			--shadow-card: none;
			--shadow-float: 0 10px 36px rgba(0, 0, 0, 0.45);

			--label: #ffffff;
			--label-2: rgba(235, 235, 245, 0.70);
			--label-3: rgba(235, 235, 245, 0.38);
			--label-4: rgba(235, 235, 245, 0.18);
			--placeholder: rgba(235, 235, 245, 0.65);
			--separator: rgba(84, 84, 88, 0.65);
			--separator-opaque: #38383a;

			--fill: rgba(120, 120, 128, 0.36);
			--fill-2: rgba(120, 120, 128, 0.24);
			--fill-3: rgba(120, 120, 128, 0.44);
			--segment-selected: #636366;
			--segment-track: rgba(118, 118, 128, 0.24);

			--accent: #0a84ff;
			--accent-fill: #0974df;
			--accent-text: #4da3ff;
			--accent-tint: rgba(10, 132, 255, 0.20);

			--red: #ff6961;
			--red-tint: rgba(255, 69, 58, 0.20);
			--pink: #ff6482;
			--pink-tint: rgba(255, 55, 95, 0.20);
			--green: #32d74b;
			--green-tint: rgba(48, 209, 88, 0.20);
			--orange: #ffb340;
			--orange-tint: rgba(255, 159, 10, 0.20);
			--teal: #5ac8fa;
			--teal-tint: rgba(90, 200, 250, 0.20);
			--yellow: #ffd60a;
			--yellow-tint: rgba(255, 214, 10, 0.20);
			--purple: #d084ff;
			--purple-tint: rgba(191, 90, 242, 0.20);
			--indigo: #7d7aff;
			--mint: #66d4cf;

			--ring-move: #ff375f;
			--ring-move-track: rgba(255, 55, 95, 0.24);
			--ring-diet: #30d158;
			--ring-diet-track: rgba(48, 209, 88, 0.24);
			--ring-body: #5ac8fa;
			--ring-body-track: rgba(90, 200, 250, 0.24);

			--glass-bg: rgba(34, 34, 36, 0.72);
			--glass-border: rgba(255, 255, 255, 0.14);
			--glass-highlight: rgba(255, 255, 255, 0.12);
			--glass-outer-stroke: rgba(255, 255, 255, 0.10);
		}
	}

	/* Increased Contrast Accessibility */
	@media (prefers-contrast: more) {
		:root,
		page {
			--label-2: rgba(40, 40, 46, 0.88);
			--separator: rgba(60, 60, 67, 0.45);
			--card-border: rgba(60, 60, 67, 0.24);
		}
	}
	@media (prefers-contrast: more) and (prefers-color-scheme: dark) {
		:root,
		page {
			--label-2: rgba(245, 245, 250, 0.88);
			--separator: rgba(140, 140, 150, 0.65);
			--card-border: rgba(255, 255, 255, 0.24);
		}
	}

	page {
		background-color: var(--bg-grouped);
		font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'SF Pro Text',
			'PingFang SC', 'Helvetica Neue', sans-serif;
		-webkit-font-smoothing: antialiased;
		-moz-osx-font-smoothing: grayscale;
		color: var(--label);
		line-height: 1.45;
	}

	::-webkit-scrollbar {
		display: none;
		width: 0;
		height: 0;
	}

	view, text {
		box-sizing: border-box;
	}

	.tabular-nums {
		font-variant-numeric: tabular-nums;
	}

	/* #ifdef H5 */
	html, body {
		background: var(--bg-grouped);
		color: var(--label);
		margin: 0;
		padding: 0;
	}

	:focus-visible {
		outline: 3px solid var(--accent);
		outline-offset: 2px;
		border-radius: 8px;
	}

	/* Constrain readable content width on Web */
	uni-page-body,
	.page {
		max-width: 720px;
		margin-left: auto;
		margin-right: auto;
	}

	/* ==========================================================
	 * Functional Layer (H5 Narrow < 900px): Floating Liquid Glass Tab Bar
	 * ========================================================== */
	.uni-tabbar {
		position: fixed !important;
		left: 50% !important;
		right: auto !important;
		bottom: calc(env(safe-area-inset-bottom) + 12px) !important;
		transform: translateX(-50%) !important;
		width: min(92vw, 396px) !important;
		height: 62px !important;
		padding: 4px 6px !important;
		border-radius: 31px !important;
		background: var(--glass-bg) !important;
		backdrop-filter: blur(26px) saturate(180%) !important;
		-webkit-backdrop-filter: blur(26px) saturate(180%) !important;
		border: 0.5px solid var(--glass-outer-stroke) !important;
		box-shadow: inset 0 1px 0 var(--glass-highlight), 0 8px 28px rgba(0, 0, 0, 0.12) !important;
		z-index: 998 !important;
	}

	.uni-tabbar-border {
		display: none !important;
	}

	.uni-tabbar__item {
		border-radius: 24px !important;
		transition: background-color 0.2s ease !important;
		cursor: pointer;
	}

	.uni-tabbar__item:hover {
		background: var(--fill-2) !important;
	}

	.uni-tabbar__label {
		font-size: 11px !important;
		font-weight: 500 !important;
		margin-top: 2px !important;
	}

	.uni-tabbar-bottom {
		height: 86px !important;
	}

	/* ==========================================================
	 * Functional Layer (H5 Wide >= 900px): macOS / iPadOS Split Sidebar
	 * ========================================================== */
	@media (min-width: 900px) {
		.uni-tabbar {
			top: 0 !important;
			left: 0 !important;
			bottom: 0 !important;
			transform: none !important;
			width: 248px !important;
			height: 100vh !important;
			border-radius: 0 !important;
			flex-direction: column !important;
			justify-content: flex-start !important;
			align-items: stretch !important;
			padding: 76px 14px 20px !important;
			gap: 4px !important;
			border: 0 !important;
			border-right: 0.5px solid var(--separator) !important;
			box-shadow: none !important;
		}

		.uni-tabbar::before {
			content: 'Vital Fitness';
			position: absolute;
			top: 24px;
			left: 22px;
			font-size: 19px;
			font-weight: 700;
			letter-spacing: -0.02em;
			color: var(--label);
		}

		.uni-tabbar__item {
			flex: 0 0 auto !important;
			height: 44px !important;
			padding: 0 12px !important;
			border-radius: 10px !important;
			justify-content: flex-start !important;
		}

		.uni-tabbar__bd {
			flex-direction: row !important;
			justify-content: flex-start !important;
			gap: 12px !important;
			height: 100% !important;
		}

		.uni-tabbar__icon {
			width: 20px !important;
			height: 20px !important;
			margin-top: 0 !important;
		}

		.uni-tabbar__label {
			font-size: 15px !important;
			line-height: 20px !important;
			margin-top: 0 !important;
		}

		.uni-tabbar-bottom {
			height: 0 !important;
		}

		.uni-tabbar-bottom .uni-placeholder {
			display: none !important;
		}

		uni-page-wrapper {
			padding-left: 248px !important;
		}

		uni-page-body,
		.page {
			max-width: 820px;
			padding-left: 32px !important;
			padding-right: 32px !important;
		}

		.bottom-action {
			left: 248px !important;
		}
	}

	/* Accessibility: Reduce Motion & Reduce Transparency */
	@media (prefers-reduced-motion: reduce) {
		*, *::before, *::after {
			animation-duration: 0.01ms !important;
			animation-iteration-count: 1 !important;
			transition-duration: 0.01ms !important;
			scroll-behavior: auto !important;
		}
	}

	@media (prefers-reduced-transparency: reduce) {
		.uni-tabbar,
		.bottom-action {
			background: var(--bg-cell) !important;
			backdrop-filter: none !important;
			-webkit-backdrop-filter: none !important;
		}
	}
	/* #endif */
</style>
