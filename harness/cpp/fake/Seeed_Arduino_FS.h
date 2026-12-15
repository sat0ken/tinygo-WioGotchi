// Host stand-in for the Seeed SD library: files held in Sim::files.
#pragma once
#include <Arduino.h>
#define SDCARD_SPI 0
namespace fs {
class File {
  std::string name; bool open=false, dir=false, writable=false; uint32_t pos=0;
public:
  File() {}
  File(const std::string& n,bool d,bool w):name(n),open(true),dir(d),writable(w) {}
  explicit operator bool() const { return open; }
  void close() { open=false; }
  void flush() {}
  bool isDirectory() const { return dir; }
  uint32_t size() const { auto it=sim.files.find(name); return it==sim.files.end() ? 0 : uint32_t(it->second.size()); }
  uint32_t position() const { return pos; }
  int seek(uint32_t offset) { if(offset<=size()) { pos=offset; return 0; } return 1; }
  size_t read(void* data,size_t count) {
    auto& f=sim.files[name]; size_t n=pos>=f.size() ? 0 : std::min(count,f.size()-pos);
    memcpy(data,f.data()+pos,n); pos+=uint32_t(n); return n;
  }
  size_t write(const uint8_t* data,size_t count) {
    if(!writable) return 0;
    auto& f=sim.files[name]; if(f.size()<pos+count) f.resize(pos+count);
    memcpy(f.data()+pos,data,count); pos+=uint32_t(count); return count;
  }
};
}
struct SDClass {
  bool mounted=false;
  bool begin(int,int,unsigned long) { mounted=sim.sdInserted; return mounted; }
  void end() { mounted=false; }
  bool exists(const char* path) { return mounted && (sim.dirs.count(path) || sim.files.count(path)); }
  bool mkdir(const char* path) { if(!mounted) return false; sim.dirs.insert(path); return true; }
  fs::File open(const char* path,const char* mode) {
    if(!mounted) return fs::File();
    std::string p=path;
    if(sim.dirs.count(p)) return fs::File(p,true,false);
    if(!strcmp(mode,"r")) return sim.files.count(p) ? fs::File(p,false,false) : fs::File();
    if(!strcmp(mode,"wx") && sim.files.count(p)) return fs::File();
    sim.files[p].clear(); return fs::File(p,false,true);
  }
};
extern SDClass SD;
