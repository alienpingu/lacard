<div class="spinner" role="status" aria-label="Loading"></div>

<style>
	.spinner {
		width: 22px;
		height: 22px;
		border: 2px solid color-mix(in srgb, currentColor 22%, transparent);
		border-top-color: currentColor;
		border-radius: 50%;
		animation: spin 0.8s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.spinner {
			animation-duration: 2s;
		}
	}
</style>
