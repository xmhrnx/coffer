@import Foundation;
@import Security;
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>
#include <mach/message.h>

// Use the kernel audit token (including PID generation), never a PID supplied
// by the client. The installed app is the trust anchor for ad-hoc builds.
static NSDictionary *signingInfo(SecCodeRef code) {
    CFDictionaryRef info = NULL;
    if (SecCodeCopySigningInformation(code, kSecCSSigningInformation, &info) != errSecSuccess)
        return nil;
    return CFBridgingRelease(info);
}

static BOOL checkApp(SecCodeRef peer, BOOL orchard) {
    NSString *name = orchard ? @"Orchard" : @"Coffer";
    NSString *identifier = orchard ? @"com.orchard.app" : @"app.coffer";
    NSDictionary *info = signingInfo(peer);
    if (![info[(__bridge NSString *)kSecCodeInfoIdentifier] isEqual:identifier]) return NO;
    if (SecCodeCheckValidity(peer, kSecCSStrictValidate | kSecCSNoNetworkAccess, NULL) != errSecSuccess) return NO;

    SecCodeRef selfCode = NULL;
    if (SecCodeCopySelf(kSecCSDefaultFlags, &selfCode) != errSecSuccess) return NO;
    NSString *teamKey = (__bridge NSString *)kSecCodeInfoTeamIdentifier;
    NSString *team = signingInfo(selfCode)[teamKey];
    CFRelease(selfCode);
    if (team.length && info[teamKey]) {
        if (![info[teamKey] isEqual:team]) return NO;
        SecRequirementRef req = NULL;
        if (SecRequirementCreateWithString(CFSTR("anchor apple generic"), kSecCSDefaultFlags, &req) != errSecSuccess) return NO;
        BOOL valid = SecCodeCheckValidity(peer, kSecCSStrictValidate | kSecCSNoNetworkAccess, req) == errSecSuccess;
        CFRelease(req);
        return valid;
    }

    // An ad-hoc identifier alone is forgeable. Bind it to the exact running
    // executable of the system-wide installation, including its code hash.
    NSString *bundle = [NSString stringWithFormat:@"/Applications/%@.app", name];
    NSString *path = [bundle stringByAppendingFormat:@"/Contents/MacOS/%@", name];
    NSURL *exe = info[(__bridge NSString *)kSecCodeInfoMainExecutable];
    if (![exe.path isEqual:path] || ![path.stringByResolvingSymlinksInPath isEqual:path]) return NO;
    SecStaticCodeRef installed = NULL;
    if (SecStaticCodeCreateWithPath((__bridge CFURLRef)[NSURL fileURLWithPath:bundle], kSecCSDefaultFlags, &installed) != errSecSuccess) return NO;
    CFDictionaryRef disk = NULL;
    OSStatus result = SecCodeCopySigningInformation(installed, kSecCSSigningInformation, &disk);
    CFRelease(installed);
    if (result != errSecSuccess) return NO;
    NSDictionary *onDisk = CFBridgingRelease(disk);
    NSString *hashKey = (__bridge NSString *)kSecCodeInfoUnique;
    return [info[hashKey] isEqual:onDisk[hashKey]];
}

int verifyLocalApp(int fd, int orchard) {
    @autoreleasepool {
        uid_t user;
        gid_t group;
        audit_token_t token;
        socklen_t len = sizeof(token);
        if (getpeereid(fd, &user, &group) || user != geteuid() ||
            getsockopt(fd, SOL_LOCAL, LOCAL_PEERTOKEN, &token, &len) || len != sizeof(token)) return 0;
        NSDictionary *attrs = @{(__bridge NSString *)kSecGuestAttributeAudit:
                                [NSData dataWithBytes:&token length:sizeof(token)]};
        SecCodeRef peer = NULL;
        if (SecCodeCopyGuestWithAttributes(NULL, (__bridge CFDictionaryRef)attrs, kSecCSDefaultFlags, &peer) != errSecSuccess) return 0;
        BOOL valid = checkApp(peer, orchard);
        CFRelease(peer);
        return valid;
    }
}
