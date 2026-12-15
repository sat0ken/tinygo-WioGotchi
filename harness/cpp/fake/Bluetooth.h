// Host stand-in for Bluetooth.h: a radio that never finds anyone.
#pragma once
#include "Social.h"
namespace gopher {
class Bluetooth {
public:
  void setEnabled(bool,const Model&) {}
  void advertise(const Model&) {}
  unsigned scan(Profile*,uint64_t) { return 0; }
  bool connect(unsigned) { return false; }
  bool send(const Message&) { return false; }
  bool receive(Message&) { return false; }
  bool lost() { return false; }
  void disconnect() {}
};
}
