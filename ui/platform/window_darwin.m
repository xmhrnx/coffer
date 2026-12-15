//go:build darwin

@import AppKit;
#import <QuartzCore/CAMetalLayer.h>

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
		// Each Retina drawable is a full-size BGRA surface (14 MiB for
		// 1180 by 780 points at 2x). Two suffice for this event-driven UI.
		if ([v.layer isKindOfClass:[CAMetalLayer class]]) {
			CAMetalLayer *layer = (CAMetalLayer *)v.layer;
			layer.maximumDrawableCount = 2;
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
