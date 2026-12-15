#pragma once
#include <Arduino.h>
namespace gopher {
class Backlight {
  uint8_t percent=100;
public:
  uint8_t brightness() const { return percent; }
  void begin() { fprintf(sim.trace,"B %u 100\n",sim.ms); }
  void setBrightness(uint8_t value) { percent=value>100 ? 100 : value; fprintf(sim.trace,"B %u %u\n",sim.ms,percent); }
  void interrupt() {}
};
}
#define TC1_Handler TC1_Handler_unused
