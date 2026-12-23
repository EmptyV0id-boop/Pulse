#import "Reader.h"
#import <Foundation/Foundation.h>
#import <IOKit/IOKitLib.h>
#import <mach/mach.h>
#import <libproc.h>
#import <sys/resource.h>
#import <ifaddrs.h>
#import <net/if.h>
#import <net/if_dl.h>

uint64_t pulseFootprint(int pid) {
    rusage_info_v2 info = {0};
    return proc_pid_rusage(pid, RUSAGE_INFO_V2, (rusage_info_t *)&info) == 0 ? info.ri_phys_footprint : 0;
}

static void devices(PulseSample *p, BOOL gpu) {
    io_iterator_t it;
    if (IOServiceGetMatchingServices(kIOMainPortDefault, IOServiceMatching(gpu ? "IOAccelerator" : "IOBlockStorageDriver"), &it) != KERN_SUCCESS) return;
    io_object_t obj;
    while ((obj = IOIteratorNext(it))) {
        NSDictionary *stats = CFBridgingRelease(IORegistryEntryCreateCFProperty(obj,
            gpu ? CFSTR("PerformanceStatistics") : CFSTR("Statistics"), kCFAllocatorDefault, 0));
        IOObjectRelease(obj);
        if (![stats isKindOfClass:NSDictionary.class]) continue;
        if (gpu) {
            NSNumber *n = stats[@"Device Utilization %"];
            if ([n isKindOfClass:NSNumber.class] && n.doubleValue >= 0 && n.doubleValue <= 100)
                p->gpu = MAX(p->gpu, n.intValue);
        } else if (stats[@"Bytes (Read)"] && stats[@"Bytes (Write)"]) {
            p->readBytes += [stats[@"Bytes (Read)"] unsignedLongLongValue];
            p->writtenBytes += [stats[@"Bytes (Write)"] unsignedLongLongValue];
            p->diskOK = 1;
        }
    }
    IOObjectRelease(it);
}

PulseSample pulseRead(void) {
    PulseSample p = {.gpu = -1};
    mach_port_t host = mach_host_self();
    host_cpu_load_info_data_t ticks;
    mach_msg_type_number_t count = HOST_CPU_LOAD_INFO_COUNT;
    if (host_statistics(host, HOST_CPU_LOAD_INFO, (host_info_t)&ticks, &count) == KERN_SUCCESS) {
        p.busy = (uint64_t)ticks.cpu_ticks[CPU_STATE_USER] + ticks.cpu_ticks[CPU_STATE_SYSTEM] + ticks.cpu_ticks[CPU_STATE_NICE];
        p.idle = ticks.cpu_ticks[CPU_STATE_IDLE];
    }
    vm_statistics64_data_t vm;
    count = HOST_VM_INFO64_COUNT;
    if (host_statistics64(host, HOST_VM_INFO64, (host_info64_t)&vm, &count) == KERN_SUCCESS) {
        p.compressed = (uint64_t)vm.compressor_page_count * vm_page_size;
        p.memory = ((uint64_t)vm.wire_count + vm.internal_page_count - MIN(vm.internal_page_count, vm.purgeable_count)) * vm_page_size + p.compressed;
    }
    mach_port_deallocate(mach_task_self(),host);
    struct ifaddrs *list;
    if (!getifaddrs(&list)) {
        for (struct ifaddrs *a=list; a; a=a->ifa_next) {
            if (!a->ifa_addr || a->ifa_addr->sa_family!=AF_LINK || !a->ifa_data ||
                !(a->ifa_flags & IFF_UP) || strncmp(a->ifa_name,"en",2)) continue;
            struct if_data *d = a->ifa_data;
            p.input += d->ifi_ibytes;
            p.output += d->ifi_obytes;
            p.networkOK = 1;
        }
        freeifaddrs(list);
    }
    devices(&p, YES);
    devices(&p, NO);
    return p;
}

#ifdef PULSE_TEST
int main(void) {
    @autoreleasepool {
        PulseSample a=pulseRead();
        [NSThread sleepForTimeInterval:0.4];
        PulseSample b=pulseRead();
        NSCAssert(b.busy+b.idle > a.busy+a.idle && b.memory > 0, @"Missing host counters");
        NSCAssert(b.gpu >= -1 && b.gpu <= 100, @"Invalid utilization");
        NSCAssert(pulseFootprint(NSProcessInfo.processInfo.processIdentifier)>0, @"Missing memory footprint");
        NSLog(@"Host counters OK");
    }
}
#endif
