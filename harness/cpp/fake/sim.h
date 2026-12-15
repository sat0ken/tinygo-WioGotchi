// Shared simulated board state for the host build of the original firmware.
#pragma once
#include <stdint.h>
#include <stdio.h>
#include <map>
#include <set>
#include <string>
#include <vector>
struct Sim {
  uint32_t ms=0, loopCost=0;
  bool keys[8]={};
  int16_t accel[3]={0,0,16000};
  bool accelOk=true;
  uint16_t light=1000;
  float mic=10;
  uint32_t rtcAt=0, rtcValue=0, compiled=1765800000;
  bool sdInserted=true;
  std::string serialIn;
  std::vector<uint8_t> flash=std::vector<uint8_t>(4*1024*1024,0xff);
  std::map<std::string,std::vector<uint8_t>> files;
  std::set<std::string> dirs;
  FILE* trace=stdout;
  uint32_t rtcNow() const { return rtcValue ? rtcValue+(ms-rtcAt)/1000 : 0; }
};
extern Sim sim;
