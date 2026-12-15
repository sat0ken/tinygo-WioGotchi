// Writes flash images (and SD slot files) holding saves from every schema the
// original firmware can load, using the original Model/Journal code. The
// harness boots both builds from them. usage: makesave OUTDIR
#include <stdio.h>
#include <string>
#include <vector>
#include <cstring>
#include "Model.h"
#include "Journal.h"
using namespace gopher;
constexpr uint32_t Base=4*1024*1024-8*32768;
constexpr uint64_t Device=0x1234567890abcdefull;
static Model baby(uint32_t hour=8) {
  Model m; m.begin(20000*Day+hour*Hour,12345,Device); m.settings.configured=1;
  m.pet.stage=Stage::Baby; m.pet.born=m.now; return m;
}
static std::vector<uint8_t> slot(const uint8_t* payload,size_t size,uint32_t sequence) {
  std::vector<uint8_t> out(sizeof(SaveHeader)+size+4);
  SaveHeader h={JournalMagic,2,sequence,uint32_t(size),~crcUpdate(0xffffffff,payload,size)};
  uint32_t commit=JournalCommit;
  memcpy(out.data(),&h,sizeof(h)); memcpy(out.data()+sizeof(h),payload,size); memcpy(out.data()+sizeof(h)+size,&commit,4);
  return out;
}
static void write(const std::string& path,const std::vector<uint8_t>& bytes) {
  FILE* f=fopen(path.c_str(),"wb"); fwrite(bytes.data(),1,bytes.size(),f); fclose(f);
}
static void image(const std::string& dir,const char* name,const std::vector<uint8_t>& s,unsigned index=0) {
  std::vector<uint8_t> flash(4*1024*1024,255);
  memcpy(flash.data()+Base+index*JournalSlotSize,s.data(),s.size());
  write(dir+"/"+name+".flash",flash); write(dir+"/"+name+".slot",s);
}
static std::vector<uint8_t> bytes(const Model& m,size_t size=sizeof(Model)) {
  const uint8_t* p=reinterpret_cast<const uint8_t*>(&m); return std::vector<uint8_t>(p,p+size);
}
int main(int argc,char** argv) {
  std::string dir=argc>1 ? argv[1] : ".";
  Model original=baby(); original.generation=14; strcpy(original.settings.username,"saved-player");
  original.pet.bond=4321; original.pet.food=6789; original.pet.joy=7654;
  original.recordVisit(2,"old-friend");
  original.memoryCount=1; original.memories[0].generation=13; original.memories[0].lived=6*Day;
  original.memories[0].stage=Stage::Adult; original.memories[0].form=Form::Happy; original.memories[0].cause=Cause::Age;
  for(unsigned found=0;found<2;++found) {
    auto payload=bytes(original,LegacyModelSize);
    uint32_t schema=2; memcpy(payload.data(),&schema,4);
    size_t flags=offsetof(Model,pet);
    payload[flags+4]=3; payload[flags+5]=uint8_t(found); payload[flags+6]=0xa5; payload[flags+7]=0x5a;
    image(dir,found ? "v2-found" : "v2",slot(payload.data(),payload.size(),7));
  }
  { Model m=baby(); m.schema=3; m.pet.nextDebug=m.now+30*Minute; auto p=bytes(m); image(dir,"v3",slot(p.data(),p.size(),3)); }
  { Model m=baby(); m.schema=4; m.pet.bugs=2; m.pet.bugMinutes=0xbeef; auto p=bytes(m); image(dir,"v4",slot(p.data(),p.size(),1)); }
  { Model m=baby(); m.schema=4; m.pet.risk=60000; auto p=bytes(m); image(dir,"v4-risk",slot(p.data(),p.size(),1)); }
  { Model m=baby(); m.generation=15; m.pet.traits.movement[1]=2; auto p=bytes(m,LegacyModelSize);
    uint32_t schema=5; memcpy(p.data(),&schema,4); image(dir,"v5",slot(p.data(),p.size(),42),3); }
  { Model m=baby(); m.schema=6; m.catchBest=0xdeadbeefu; m.generation=15; m.souvenirs.counts[0]=2; m.souvenirs.displayed[0]=0;
    auto p=bytes(m); image(dir,"v6",slot(p.data(),p.size(),42),7); }
  { // A grown adult with friends, memories and souvenirs, in the current format.
    Model m=baby(); strcpy(m.settings.username,"avocadoneko"); m.pet.stage=Stage::Adult; m.pet.form=Form::Happy;
    m.pet.born=m.now-5*Day; m.catchBest=12; m.generation=3;
    m.recordVisit(7,"friend-a"); m.recordVisit(9,"friend-b",true);
    m.memoryCount=2; for(unsigned i=0;i<2;++i) { m.memories[i].generation=i+1; m.memories[i].lived=(4+i)*Day;
      m.memories[i].stage=Stage::Adult; m.memories[i].form=Form(i*3); m.memories[i].cause=Cause::Age; }
    for(unsigned k=0;k<SouvenirCount;++k) m.souvenirs.counts[k]=uint16_t(k%3);
    m.souvenirs.displayed[0]=1; m.souvenirs.displayed[1]=4;
    auto p=bytes(m); image(dir,"v7-adult",slot(p.data(),p.size(),9),5);
  }
}
