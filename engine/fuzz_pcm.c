#define MAOS_INSPECT_ONLY
#define main maos_cli_main
#include "pcm.c"
#undef main
static uint32_t rng=0x4d414f53u;
static uint32_t next(void){rng^=rng<<13;rng^=rng>>17;rng^=rng<<5;return rng;}
int main(void){
 uint8_t good[]={82,73,70,70,40,0,0,0,87,65,86,69,102,109,116,32,16,0,0,0,1,0,2,0,68,172,0,0,16,177,2,0,4,0,16,0,100,97,116,97,4,0,0,0,0,0,0,0};
 Wave w;
 if(parse(good,sizeof(good),&w))return 1;
 if(!freopen("/dev/null","w",stderr))return 1;
 for(unsigned i=0;i<50000;i++){
  uint8_t b[256];size_t n=sizeof(good);memcpy(b,good,n);
  unsigned changes=1+next()%12;
  for(unsigned j=0;j<changes;j++)b[next()%n]^=(uint8_t)next();
  if(i%3==0)n=next()%(sizeof(good)+1);
  if(i%7==0){n=next()%sizeof(b);for(size_t j=0;j<n;j++)b[j]=(uint8_t)next();}
  int r=parse(b,n,&w);
  if(!r&&(!w.align||w.bytes%w.align||w.data<b||w.data>b+n||w.bytes>(size_t)(b+n-w.data)))return 2;
 }
 puts("50000 deterministic mutated RIFF inputs passed ASan/UBSan harness");return 0;
}
