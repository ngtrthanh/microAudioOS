/* mAOS strict stereo PCM player. Native RIFF/WAVE PCM only. */
#define _GNU_SOURCE
#define _POSIX_C_SOURCE 200809L
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <sys/mman.h>
#include <unistd.h>
#include <errno.h>
#include <sched.h>
#ifndef MAOS_INSPECT_ONLY
#include <alsa/asoundlib.h>
#endif
/* Format ceiling only; the receiver applies the RAM-based limit. */
#define LIMIT 0x7fffffffu
typedef struct { unsigned rate, channels, bits, valid, align; const uint8_t *data; size_t bytes; } Wave;
static uint16_t u16(const uint8_t *p){return (uint16_t)p[0]|(uint16_t)p[1]<<8;}
static uint32_t u32(const uint8_t *p){return (uint32_t)p[0]|(uint32_t)p[1]<<8|(uint32_t)p[2]<<16|(uint32_t)p[3]<<24;}
static int bad(const char *s){fprintf(stderr,"mAOS: %s\n",s);return -1;}
static int parse(const uint8_t *p,size_t n,Wave *w){
 static const uint8_t pcm_guid[16]={1,0,0,0,0,0,16,0,128,0,0,170,0,56,155,113};
 int fmt=0,data=0;size_t pos=12;
 memset(w,0,sizeof(*w));
 if(n<12||n>LIMIT||memcmp(p,"RIFF",4)||memcmp(p+8,"WAVE",4)||(uint64_t)u32(p+4)+8!=n)return bad("invalid RIFF size or type");
 while(pos<n){
  if(n-pos<8)return bad("truncated chunk header");
  const uint8_t *h=p+pos;size_t len=u32(h+4);pos+=8;
  if(len>n-pos||((len&1)&&len==n-pos))return bad("truncated chunk or padding");
  const uint8_t *b=p+pos;
  if(!memcmp(h,"fmt ",4)){
   if(fmt++||len<16)return bad("invalid fmt chunk");
   unsigned type=u16(b),byte_rate=u32(b+8);
   w->channels=u16(b+2);w->rate=u32(b+4);w->align=u16(b+12);w->bits=u16(b+14);w->valid=w->bits;
   if(type==0xfffe){
    if(len<40||u16(b+16)<22||(size_t)u16(b+16)+18>len||memcmp(b+24,pcm_guid,16))return bad("unsupported extensible format");
    w->valid=u16(b+18);unsigned mask=u32(b+20);if(mask!=0&&mask!=3)return bad("unsupported stereo channel map");
   }else if(type!=1)return bad("not integer PCM");
   if(w->channels!=2||w->rate<8000||w->rate>384000||!(w->bits==16||w->bits==24||w->bits==32)||w->align!=2*w->bits/8||byte_rate!=w->rate*w->align||!(w->valid==w->bits||(w->bits==32&&w->valid==24)))return bad("unsupported or inconsistent PCM parameters");
  }else if(!memcmp(h,"data",4)){
   if(data++)return bad("duplicate data chunk");
   w->data=b;w->bytes=len;
  }
  pos+=len+(len&1);
 }
 if(!fmt||!data||!w->bytes||w->bytes%w->align)return bad("missing or incomplete PCM frames");
 if(w->bits==32&&w->valid==24){for(size_t i=0;i<w->bytes;i+=4)if(w->data[i])return bad("nonzero padding in 24-in-32 PCM");}
 return 0;
}
typedef struct { unsigned period,buffer; int cpu; } Profile;
static int profile(const char *name,Profile *p){
 p->period=125000;p->buffer=500000;p->cpu=-1;
 if(!strcmp(name,"balanced"))return 0;
 if(strcmp(name,"quiet")&&strcmp(name,"pinned"))return bad("unknown playback profile");
 p->period=250000;p->buffer=1000000;
 if(!strcmp(name,"pinned")){
  cpu_set_t allowed;CPU_ZERO(&allowed);
  if(sched_getaffinity(0,sizeof(allowed),&allowed))return bad("cannot read CPU affinity");
  int count=CPU_COUNT(&allowed);
  if(count<2)return bad("pinned profile needs at least two allowed CPUs");
  for(int i=CPU_SETSIZE-1;i>=0;i--)if(CPU_ISSET(i,&allowed)){p->cpu=i;break;}
 }
 return 0;
}
#ifndef MAOS_INSPECT_ONLY
static int play(const char *dev,const Wave *w,const char *name){
 Profile p;if(profile(name,&p))return -1;
 if(p.cpu>=0){cpu_set_t set;CPU_ZERO(&set);CPU_SET(p.cpu,&set);if(sched_setaffinity(0,sizeof(set),&set))return bad("cannot apply playback CPU affinity");}

 snd_pcm_t *pcm=NULL;snd_pcm_hw_params_t *hw=NULL;int rc=-1,err;unsigned actual,channels,period=p.period,buffer=p.buffer;int dir=0; snd_pcm_format_t got;
 snd_pcm_format_t format=w->bits==16?SND_PCM_FORMAT_S16_LE:w->bits==24?SND_PCM_FORMAT_S24_3LE:SND_PCM_FORMAT_S32_LE;
 int repack=0;
 #define ALSA(x) do{err=(x);if(err<0){fprintf(stderr,"mAOS ALSA: %s: %s\n",#x,snd_strerror(err));goto done;}}while(0)
 if(strncmp(dev,"hw:",3)||!dev[3])return bad("hardware ALSA device required");
 ALSA(snd_pcm_open(&pcm,dev,SND_PCM_STREAM_PLAYBACK,0));
 ALSA(snd_pcm_hw_params_malloc(&hw));
 ALSA(snd_pcm_hw_params_any(pcm,hw));
 ALSA(snd_pcm_hw_params_set_access(pcm,hw,SND_PCM_ACCESS_RW_INTERLEAVED));
 ALSA(snd_pcm_hw_params_set_rate_resample(pcm,hw,0));
 ALSA(snd_pcm_hw_params_set_channels(pcm,hw,w->channels));
 ALSA(snd_pcm_hw_params_set_rate(pcm,hw,w->rate,0));
 err=snd_pcm_hw_params_set_format(pcm,hw,format);
 if(err<0&&w->bits<32){format=SND_PCM_FORMAT_S32_LE;repack=1;ALSA(snd_pcm_hw_params_set_format(pcm,hw,format));}
 else if(err<0){fprintf(stderr,"mAOS ALSA: unsupported format: %s\n",snd_strerror(err));goto done;}
 ALSA(snd_pcm_hw_params_set_period_time_near(pcm,hw,&period,&dir));
 ALSA(snd_pcm_hw_params_set_buffer_time_near(pcm,hw,&buffer,&dir));
 ALSA(snd_pcm_hw_params(pcm,hw));
 ALSA(snd_pcm_hw_params_current(pcm,hw));
 ALSA(snd_pcm_hw_params_get_rate(hw,&actual,&dir));
 ALSA(snd_pcm_hw_params_get_channels(hw,&channels));
 ALSA(snd_pcm_hw_params_get_format(hw,&got));
 int sbits=snd_pcm_hw_params_get_sbits(hw);
 if(sbits<(int)w->valid||actual!=w->rate||channels!=w->channels||got!=format){bad("negotiated hardware parameters mismatch");goto done;}
 ALSA(snd_pcm_hw_params_get_period_time(hw,&period,&dir));
 ALSA(snd_pcm_hw_params_get_buffer_time(hw,&buffer,&dir));
 fprintf(stderr,"mAOS profile=%s period_us=%u buffer_us=%u pinned_cpu=%d\n",name,period,buffer,p.cpu);
 fprintf(stderr,"mAOS hardware PCM rate=%u channels=%u format=%s source_valid_bits=%u repack=%d\n",actual,channels,snd_pcm_format_name(got),w->valid,repack);
 const size_t frames=w->bytes/w->align;size_t offset=0;uint8_t converted[4096*8];
 while(offset<frames){
  size_t count=frames-offset;if(count>4096)count=4096;
  const uint8_t *src=w->data+offset*w->align;const uint8_t *out=src;
  if(repack){unsigned stride=w->bits/8,pad=4-stride;for(size_t i=0;i<count*2;i++){memset(converted+4*i,0,pad);memcpy(converted+4*i+pad,src+stride*i,stride);}out=converted;}
  snd_pcm_sframes_t wrote=snd_pcm_writei(pcm,out,count);
  if(wrote<0){fprintf(stderr,"mAOS ALSA write failed: %s\n",snd_strerror((int)wrote));goto done;}
  if(!wrote||(size_t)wrote>count){bad("invalid ALSA write count");goto done;}
  offset+=(size_t)wrote;
 }
 ALSA(snd_pcm_drain(pcm));rc=0;
 done: if(hw)snd_pcm_hw_params_free(hw);if(pcm){if(rc)snd_pcm_drop(pcm);snd_pcm_close(pcm);}return rc;
 #undef ALSA
}
#endif
int main(int argc,char **argv){
 if(argc==3&&!strcmp(argv[1],"--profile-info")){Profile p;if(profile(argv[2],&p))return 1;printf("profile=%s period_us=%u buffer_us=%u candidate_cpu=%d\n",argv[2],p.period,p.buffer,p.cpu);return 0;}
 int inspect=argc==3&&!strcmp(argv[1],"--inspect");
 if(argc!=3&&argc!=4){fprintf(stderr,"usage: %s --inspect FILE | --profile-info NAME | hw:ID FILE [balanced|quiet|pinned]\n",argv[0]);return 2;}
#ifdef MAOS_INSPECT_ONLY
 if(!inspect)return 2;
#endif
 int fd=open(argv[2],O_RDONLY|O_NOFOLLOW);if(fd<0){perror("open");return 1;}
 struct stat s;if(fstat(fd,&s)||!S_ISREG(s.st_mode)||s.st_size<12||s.st_size>LIMIT){close(fd);return bad("invalid file size/type"),1;}
 size_t n=(size_t)s.st_size;void *p=mmap(NULL,n,PROT_READ,MAP_PRIVATE,fd,0);close(fd);if(p==MAP_FAILED){perror("mmap");return 1;}
 Wave w;int rc=parse(p,n,&w);
 if(!rc){if(inspect)printf("PCM rate=%u channels=%u bits=%u valid=%u frames=%zu\n",w.rate,w.channels,w.bits,w.valid,w.bytes/w.align);
#ifndef MAOS_INSPECT_ONLY
 else rc=play(argv[1],&w,argc==4?argv[3]:"balanced");
#endif
 }
 munmap(p,n);return rc?1:0;
}
