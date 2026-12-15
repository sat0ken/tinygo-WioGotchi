#pragma once
#include <stdint.h>
#include <stddef.h>
#include <string.h>
#include <math.h>
#include "sim.h"
enum { LOW=0, HIGH=1, INPUT=0, OUTPUT=1, INPUT_PULLUP=2 };
enum { WIO_5S_LEFT=100, WIO_5S_RIGHT, WIO_5S_UP, WIO_5S_DOWN, WIO_5S_PRESS, WIO_KEY_C, WIO_KEY_B, WIO_KEY_A,
  WIO_MIC, WIO_LIGHT, WIO_BUZZER, LCD_BACKLIGHT, SDCARD_DET_PIN, SDCARD_SS_PIN };
inline uint32_t millis() { return sim.ms; }
inline uint32_t micros() { return sim.ms*1000u; }
inline void delay(uint32_t ms) { sim.ms+=ms; }
inline void pinMode(int,int) {}
inline void digitalWrite(int,int) {}
inline int digitalRead(int pin) {
  if(pin>=WIO_5S_LEFT && pin<=WIO_KEY_A) return sim.keys[pin-WIO_5S_LEFT] ? LOW : HIGH;
  if(pin==SDCARD_DET_PIN) return sim.sdInserted ? LOW : HIGH;
  return HIGH;
}
inline int analogRead(int pin) { return pin==WIO_LIGHT ? sim.light : 0; }
inline void analogReadResolution(int) {}
inline void tone(int,unsigned hz,unsigned long ms) { fprintf(sim.trace,"T %u %u %lu\n",sim.ms,hz,ms); }
inline void noTone(int) { fprintf(sim.trace,"N %u\n",sim.ms); }
struct SerialPort {
  void begin(unsigned long) {}
  int available() { return int(sim.serialIn.size()); }
  int read() { if(sim.serialIn.empty()) return -1; int c=(unsigned char)sim.serialIn[0]; sim.serialIn.erase(0,1); return c; }
  void out(const char* s) { fputs(s,sim.trace); }
  void print(const char* s) { out(s); }
  void print(char c) { fputc(c,sim.trace); }
  void print(unsigned char v) { print((unsigned long)v); }
  void print(int v) { print((long)v); }
  void print(unsigned v) { print((unsigned long)v); }
  void print(long v) { fprintf(sim.trace,"%ld",v); }
  void print(unsigned long v) { fprintf(sim.trace,"%lu",v); }
  void print(short v) { print((long)v); }
  void print(unsigned short v) { print((unsigned long)v); }
  // Arduino Print::printFloat.
  void print(double number,int digits=2) {
    if(isnan(number)) { out("nan"); return; }
    if(isinf(number)) { out("inf"); return; }
    if(number>4294967040.0 || number<-4294967040.0) { out("ovf"); return; }
    if(number<0.0) { print('-'); number=-number; }
    double rounding=0.5;
    for(uint8_t i=0;i<digits;++i) rounding/=10.0;
    number+=rounding;
    unsigned long integer=(unsigned long)number; double remainder=number-(double)integer;
    print(integer); if(digits>0) print('.');
    while(digits-->0) { remainder*=10.0; unsigned toPrint=(unsigned)remainder; print(toPrint); remainder-=toPrint; }
  }
  void print(float v,int digits=2) { print(double(v),digits); }
  template<class T> void println(T v) { print(v); out("\r\n"); }
  void write(const uint8_t* p,size_t n) { fwrite(p,1,n,sim.trace); }
};
extern SerialPort Serial;
