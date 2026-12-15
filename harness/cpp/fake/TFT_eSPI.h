// Host stand-in for TFT_eSPI: an 8-bit sprite whose drawing code is copied
// from Seeed_Arduino_LCD (TFT_eSPI.cpp / Extensions/Sprite.cpp), so frames match
// the device pixel for pixel. Only what the game uses is here.
#pragma once
#include <stdint.h>
#include <string.h>
#include <stdlib.h>
#define TFT_BLACK 0x0000
#define TFT_WHITE 0xFFFF
#define transpose(a,b) { int32_t t=a; a=b; b=t; }
void harnessPresent(const uint8_t* image);
struct TFT_eSPI {
  void begin() {}
  void setRotation(int) {}
  void fillScreen(uint32_t) {}
  void setTextColor(uint32_t) {}
  void drawString(const char*,int,int,int) {}
};
class TFT_eSprite {
  uint8_t* _img8=nullptr;
  int32_t _iwidth=0,_iheight=0,_vpX=0,_vpY=0,_vpW=0,_vpH=0,_xDatum=0,_yDatum=0;
  bool _created=false,_vpOoB=false;
public:
  explicit TFT_eSprite(TFT_eSPI*) {}
  void setColorDepth(int) {}
  void* createSprite(int16_t w,int16_t h) {
    _img8=(uint8_t*)calloc(size_t(w)*h,1); _iwidth=_vpW=w; _iheight=_vpH=h; _created=_img8!=nullptr; return _img8;
  }
  void pushSprite(int,int) { harnessPresent(_img8); }
  void drawPixel(int32_t x,int32_t y,uint32_t color) {
    if (!_created || _vpOoB) return;
    x+= _xDatum; y+= _yDatum;
    if ((x < _vpX) || (y < _vpY) ||(x >= _vpW) || (y >= _vpH)) return;
    _img8[x+y*_iwidth] = (uint8_t)((color & 0xE000)>>8 | (color & 0x0700)>>6 | (color & 0x0018)>>3);
  }
  void drawFastHLine(int32_t x,int32_t y,int32_t w,uint32_t color) {
    if (!_created || _vpOoB) return;
    x+= _xDatum; y+= _yDatum;
    if ((y < _vpY) || (x >= _vpW) || (y >= _vpH)) return;
    if (x < _vpX) { w += x - _vpX; x = _vpX; }
    if ((x + w) > _vpW) w = _vpW - x;
    if (w < 1) return;
    color = (color & 0xE000)>>8 | (color & 0x0700)>>6 | (color & 0x0018)>>3;
    memset(_img8+_iwidth * y + x, (uint8_t)color, w);
  }
  void fillRect(int32_t x,int32_t y,int32_t w,int32_t h,uint32_t color) {
    if (!_created || _vpOoB) return;
    x+= _xDatum; y+= _yDatum;
    if ((x >= _vpW) || (y >= _vpH)) return;
    if (x < _vpX) { w += x - _vpX; x = _vpX; }
    if (y < _vpY) { h += y - _vpY; y = _vpY; }
    if ((x + w) > _vpW) w = _vpW - x;
    if ((y + h) > _vpH) h = _vpH - y;
    if ((w < 1) || (h < 1)) return;
    int32_t yp = _iwidth * y + x;
    color = (color & 0xE000)>>8 | (color & 0x0700)>>6 | (color & 0x0018)>>3;
    while (h--) { memset(_img8 + yp, (uint8_t)color, w); yp += _iwidth; }
  }
  void fillCircle(int32_t x0,int32_t y0,int32_t r,uint32_t color) {
    int32_t x=0, dx=1, dy=r+r, p=-(r>>1);
    drawFastHLine(x0 - r, y0, dy+1, color);
    while(x<r){
      if(p>=0) { drawFastHLine(x0 - x, y0 + r, dx, color); drawFastHLine(x0 - x, y0 - r, dx, color); dy-=2; p-=dy; r--; }
      dx+=2; p+=dx; x++;
      drawFastHLine(x0 - r, y0 + x, dy+1, color);
      drawFastHLine(x0 - r, y0 - x, dy+1, color);
    }
  }
  void fillCircleHelper(int32_t x0,int32_t y0,int32_t r,uint8_t cornername,int32_t delta,uint32_t color) {
    int32_t f=1 - r, ddF_x=1, ddF_y=-r - r, y=0;
    delta++;
    while (y < r) {
      if (f >= 0) {
        if (cornername & 0x1) drawFastHLine(x0 - y, y0 + r, y + y + delta, color);
        if (cornername & 0x2) drawFastHLine(x0 - y, y0 - r, y + y + delta, color);
        r--; ddF_y += 2; f += ddF_y;
      }
      y++; ddF_x += 2; f += ddF_x;
      if (cornername & 0x1) drawFastHLine(x0 - r, y0 + y, r + r + delta, color);
      if (cornername & 0x2) drawFastHLine(x0 - r, y0 - y, r + r + delta, color);
    }
  }
  void fillRoundRect(int32_t x,int32_t y,int32_t w,int32_t h,int32_t r,uint32_t color) {
    fillRect(x, y + r, w, h - r - r, color);
    fillCircleHelper(x + r, y + h - r - 1, r, 1, w - r - r - 1, color);
    fillCircleHelper(x + r    , y + r, r, 2, w - r - r - 1, color);
  }
  void fillTriangle(int32_t x0,int32_t y0,int32_t x1,int32_t y1,int32_t x2,int32_t y2,uint32_t color) {
    int32_t a, b, y, last;
    if (y0 > y1) { transpose(y0, y1); transpose(x0, x1); }
    if (y1 > y2) { transpose(y2, y1); transpose(x2, x1); }
    if (y0 > y1) { transpose(y0, y1); transpose(x0, x1); }
    if (y0 == y2) {
      a = b = x0;
      if (x1 < a) a = x1; else if (x1 > b) b = x1;
      if (x2 < a) a = x2; else if (x2 > b) b = x2;
      drawFastHLine(a, y0, b - a + 1, color);
      return;
    }
    int32_t dx01 = x1 - x0, dy01 = y1 - y0, dx02 = x2 - x0, dy02 = y2 - y0, dx12 = x2 - x1, dy12 = y2 - y1, sa = 0, sb = 0;
    if (y1 == y2) last = y1; else last = y1 - 1;
    for (y = y0; y <= last; y++) {
      a = x0 + sa / dy01; b = x0 + sb / dy02; sa += dx01; sb += dx02;
      if (a > b) transpose(a, b);
      drawFastHLine(a, y, b - a + 1, color);
    }
    sa = dx12 * (y - y1); sb = dx02 * (y - y0);
    for (; y <= y2; y++) {
      a = x1 + sa / dy12; b = x0 + sb / dy02; sa += dx12; sb += dx02;
      if (a > b) transpose(a, b);
      drawFastHLine(a, y, b - a + 1, color);
    }
  }
  uint16_t readPixel(int32_t x,int32_t y) {
    if (_vpOoB || !_created) return 0xFFFF;
    x+= _xDatum; y+= _yDatum;
    if ((x < _vpX) || (y < _vpY) ||(x >= _vpW) || (y >= _vpH)) return 0xFFFF;
    uint16_t color = _img8[x + y * _iwidth];
    if (color != 0) {
      uint8_t blue[] = {0, 11, 21, 31};
      color = (color & 0xE0)<<8 | (color & 0xC0)<<5 | (color & 0x1C)<<6 | (color & 0x1C)<<3 | blue[color & 0x03];
    }
    return color;
  }
};
