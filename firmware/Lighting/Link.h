#pragma once
#include "RemoteControl.h"
namespace lighting {
void initLink();
void startLink();
void serviceLink(RemoteControl &remote);
void copyState(State &state);
bool configureLink(char *args);
bool linkOnline();
}
