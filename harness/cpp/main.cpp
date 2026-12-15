// Runs the original Gopher.ino on the host against a scripted board and
// prints a trace (frames, tones, backlight, serial output) that the Go port
// must reproduce byte for byte. See harness/README.md.
#include <fstream>
#include <iostream>
#include <sstream>
#include <stdlib.h>
#include "sim.h"
Sim sim;
#include "Gopher.ino"
SerialPort Serial;
SDClass SD;

static uint64_t fnv(const uint8_t* p,size_t n) {
  uint64_t h=14695981039346656037ull;
  for(size_t i=0;i<n;++i) { h^=p[i]; h*=1099511628211ull; }
  return h;
}
// FRAME_AT=<ms> FRAME_OUT=<file.ppm> saves the frame presented at that time.
static void dumpFrame(const uint8_t* image) {
  const char* at=getenv("FRAME_AT"); const char* path=getenv("FRAME_OUT");
  if(!at || !path || strtoul(at,nullptr,10)!=sim.ms) return;
  FILE* f=fopen(path,"wb"); fprintf(f,"P6\n320 240\n255\n");
  const uint8_t blue[]={0,11,21,31};
  for(int i=0;i<320*240;++i) {
    uint16_t c=image[i]; if(c) c=(c&0xE0)<<8|(c&0xC0)<<5|(c&0x1C)<<6|(c&0x1C)<<3|blue[c&3];
    uint8_t rgb[]={uint8_t(((c>>11)&31)*255/31),uint8_t(((c>>5)&63)*255/63),uint8_t((c&31)*255/31)}; fwrite(rgb,1,3,f);
  }
  fclose(f);
}
void harnessPresent(const uint8_t* image) {
  dumpFrame(image);
  fprintf(sim.trace,"F %u %016llx\n",sim.ms,(unsigned long long)fnv(image,320*240));
}
static bool readFile(const std::string& path,std::vector<uint8_t>& out) {
  std::ifstream f(path,std::ios::binary); if(!f) return false;
  out.assign(std::istreambuf_iterator<char>(f),{}); return true;
}
int main(int argc,char** argv) {
  if(argc<2) { fprintf(stderr,"usage: %s script [flash-out]\n",argv[0]); return 2; }
  std::ifstream script(argv[1]); std::string line;
  while(std::getline(script,line)) {
    std::istringstream in(line); std::string op; if(!(in>>op) || op[0]=='#') continue;
    if(op=="rtc") { in>>sim.rtcValue; sim.rtcAt=sim.ms; }
    else if(op=="compiled") in>>sim.compiled;
    else if(op=="cost") in>>sim.loopCost;
    else if(op=="light") in>>sim.light;
    else if(op=="mic") in>>sim.mic;
    else if(op=="accel") { int x,y,z; in>>x>>y>>z; sim.accel[0]=int16_t(x); sim.accel[1]=int16_t(y); sim.accel[2]=int16_t(z); }
    else if(op=="accelok") { int v; in>>v; sim.accelOk=v; }
    else if(op=="sd") { int v; in>>v; sim.sdInserted=v; }
    else if(op=="key") { int i,v; in>>i>>v; sim.keys[i]=v; }
    else if(op=="serial") { std::string s; in>>s; sim.serialIn+=s; }
    else if(op=="warp") { uint32_t s; in>>s; if(sim.rtcValue) sim.rtcValue+=s; }
    else if(op=="flash") { std::string p; in>>p; if(!readFile(p,sim.flash)) { fprintf(stderr,"cannot read %s\n",p.c_str()); return 1; } sim.flash.resize(4*1024*1024,0xff); }
    else if(op=="sdslot") {
      std::string p; unsigned slot; in>>p>>slot; std::vector<uint8_t> data;
      if(!readFile(p,data)) { fprintf(stderr,"cannot read %s\n",p.c_str()); return 1; }
      const char* dirs[]={"/WIOGOTCH","/WIOGOTCH/12345678","/WIOGOTCH/12345678/90abcdef"};
      for(auto d:dirs) sim.dirs.insert(d);
      sim.files["/WIOGOTCH/12345678/90abcdef/N"+std::to_string(slot)+".SAV"]=data;
    }
    else if(op=="boot") { fprintf(sim.trace,"boot %u\n",sim.ms); setup(); }
    else if(op=="press") {
      int i; in>>i; sim.keys[i]=true; uint32_t start=sim.ms;
      while(sim.ms-start<100) { loop(); sim.ms+=sim.loopCost; }
      sim.keys[i]=false; start=sim.ms;
      while(sim.ms-start<300) { loop(); sim.ms+=sim.loopCost; }
    }
    else if(op=="run") {
      uint32_t span; in>>span; uint32_t start=sim.ms;
      while(sim.ms-start<span) { loop(); sim.ms+=sim.loopCost; }
    } else { fprintf(stderr,"unknown op %s\n",op.c_str()); return 1; }
  }
  fprintf(sim.trace,"flash %016llx\n",(unsigned long long)fnv(sim.flash.data(),sim.flash.size()));
  for(auto& d:sim.dirs) fprintf(sim.trace,"dir %s\n",d.c_str());
  for(auto& f:sim.files) fprintf(sim.trace,"file %s %zu %016llx\n",f.first.c_str(),f.second.size(),(unsigned long long)fnv(f.second.data(),f.second.size()));
  if(argc>2) { std::ofstream o(argv[2],std::ios::binary); o.write((const char*)sim.flash.data(),sim.flash.size()); }
}
