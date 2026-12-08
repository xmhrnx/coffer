//go:build darwin

@import AppKit;

static void cofferShowButtons(NSWindow *w) {
	NSWindowButton kinds[] = {NSWindowCloseButton, NSWindowMiniaturizeButton, NSWindowZoomButton};
	for (int i = 0; i < 3; i++) {
		NSButton *b = [w standardWindowButton:kinds[i]];
		if (b.hidden) {
			b.hidden = NO;
		}
	}
}

// cofferNativeWindowButtons shows the window's standard buttons, which
// Gio hides when the content extends under the title bar, and shows
// them again whenever the window updates, since Gio hides them each
// time it reconfigures the window.
void cofferNativeWindowButtons(uintptr_t view) {
	NSView *v = (__bridge NSView *)(void *)view;
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *w = v.window;
		if (w == nil) {
			return;
		}
		cofferShowButtons(w);
		[[NSNotificationCenter defaultCenter] addObserverForName:NSWindowDidUpdateNotification
		                                                  object:w
		                                                   queue:nil
		                                              usingBlock:^(NSNotification *n) {
			cofferShowButtons((NSWindow *)n.object);
		}];
	});
}
