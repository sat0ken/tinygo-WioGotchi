// Host stand-in for Hardware.h: in-memory QSPI flash, simulated RTC.
#pragma once
#include <Arduino.h>
#include "Journal.h"
#include "ClockEditor.h"
namespace gopher {
class FlashBackend {
public:
  unsigned error() const { return 0; }
  bool begin() { return true; }
  bool read(uint32_t address,void* data,size_t count) {
    if(address+count>sim.flash.size()) return false;
    memcpy(data,sim.flash.data()+address,count); return true;
  }
  bool write(uint32_t address,const void* data,size_t count) {
    if(address+count>sim.flash.size()) return false;
    const uint8_t* p=static_cast<const uint8_t*>(data);
    for(size_t i=0;i<count;++i) sim.flash[address+i]&=p[i];
    return true;
  }
  bool erase(uint32_t address,size_t count) {
    if(address%4096 || count%4096 || address+count>sim.flash.size()) return false;
    memset(sim.flash.data()+address,0xff,count); return true;
  }
};
class Clock {
public:
  bool resumed=false;
  uint32_t begin(uint32_t saved=0) {
    uint32_t current=sim.rtcNow(), compiled=sim.compiled;
    resumed=validClock(current) && (!saved || current>=saved);
    return resumed ? current : saved>compiled ? saved : compiled;
  }
  void set(uint32_t stamp) { sim.rtcValue=stamp; sim.rtcAt=sim.ms; resumed=true; }
  uint32_t now() { return sim.rtcNow(); }
};
inline uint64_t deviceIdentity() { return 0x1234567890abcdefull; }
inline float microphoneEnvelope() { return sim.mic; }
}
