# Launcher

The HiveKit launcher service manages running of plugins and monitors their running status. 

## Status

This service is in alpha. It is functional but breaking changes can be expected.


## Features

1. List, Start and Stop available plugins 
1. Generate a client auth certificate or token for plugins before start.
1. Set logging output to log files for each plugin
1. Plugin autostart on startup. Use launcher.yaml config file.
1. Send events when plugins are started and stopped

Future:
1. Support multiple concurrent launchers 
1. Track launched services by PID 
1. Detect services that were manually started
1. Monitor memory and CPU usage.
1. Auto restart service if exit with error
1. Restart service if resources (CPU, Memory) exceed configured thresholds
1. Send event when resource usage exceeds limits
2. TBD: support distributed services with launchers running on remote systems. 
1. TBD: Share status with instances running on distributed computers
2. TBD: Run eligible services on the best available runtimes 



## Summary

The launcher is a service for starting, stopping and monitoring Hub plugins follow this workflow:
```
1. Launcher starts the hub runtime as per config
   * launcher clientID is that of the binary name 
   * hub runtime creates the admin and launcher key-token credentials if they don't exist
2. Launcher connects to the hub with launcher key/token credentials
   * Connect to the auth clients service to be able to create plugin key/tokens 
3. Launcher starts each plugin in order of config
   * Create the plugin key/token files if they don't exist
   * Start the plugin
      * plugin loads key and token from files
      * plugin connects to hub runtime
      * plugin registers authz for roles allowed to use it
      * plugin waits for SIGTERM signal to stop
   * publish event
```

### Auto Restart (future)
If a plugin stops unintentionally it is automatically restarted by the launcher. If restart fails, a backoff time delays the attempt to start again. This backoff time is slowly increased until a maximum of 1 hour.

### Stopping a Plugin
To stop a plugin the launcher simply terminates the process the plugin runs in, and disables its enabled status.


### Resource monitoring (future)
While running, the launcher keeps track of the CPU and memory usage of the service. This is available upon request.

### Limitations

* The launcher will not recognize plugins started on their own. Plugins might not function properly when started twice.


## Launcher Configuration

The launcher uses the launcher.yaml configuration file for determining which plugins to start. See the included sample file for details.

Configuration worth mentioning here are:
1. createPluginCred, default True, creates an authentication token file before starting the plugin. 
2. logLevel, default 'warn', change the logging level for launcher.
3. logPlugins, default True, create a logfile for each plugin in the logs directory
4. provideServerURL, provide the plugins with the server URL --serverURL commandline, using the same URL as the launcher uses. This is only intended for agents that use a protocol that doesn't require discovery.

## Multiple Devices

In a multi-device setup, each device has a standalone launcher that can start and stop services on that device. This introduces several challenges:
1. How to differentiate the launchers themselves?
2. How to differentiate multiple instances of the same service?


## Dependencies

The launcher sends requests to these services:
* authn - create service accounts for plugins
* certs - create service client certificate for plugins


## Usage

The launcher cell is intended for use in an application or as part of a recipe. See also the hub services/launcher where it is used as a standalone launcher binary.

