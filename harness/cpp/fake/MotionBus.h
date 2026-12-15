// Host stand-in for MotionBus.h: a LIS3DH that reports Sim::accel.
#pragma once
#include <Arduino.h>
namespace gopher {
class MotionBus {
  uint8_t regs[256]={};
public:
  bool recover() { regs[0x0f]=0x33; return sim.accelOk; }
  bool write(uint8_t reg,uint8_t value) { if(!sim.accelOk) return false; regs[reg]=value; return true; }
  bool read(uint8_t reg,uint8_t* bytes,unsigned count) {
    if(!sim.accelOk || !count) return false;
    if(reg==0xa8) {
      for(unsigned i=0;i<count && i<6;++i) bytes[i]=uint8_t(uint16_t(sim.accel[i/2])>>(i%2*8));
      return true;
    }
    for(unsigned i=0;i<count;++i) bytes[i]=regs[(reg+i)&255];
    return true;
  }
};
}
