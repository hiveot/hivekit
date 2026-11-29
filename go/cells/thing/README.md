# Exposed Thing 

The exposed Thing is intended for developing IoT devices and services.

In can be embedded into an application that overrides HandleRequest, or used as a standalone cell where an application hooks into using SetAppRequestHook.

## ThingID Convention

Exposed Things can be nested. For example a 1-wire gateway is a Thing device with 1-wire devices. By convention the thingID of nested devices have the parent ID as a prefix separated with ":", eg <parent>:<child>

By convention, services that run in an application have the application ID as their prefix. To support multiple instances on different hosts a different applicationID can be specified using the "clientID" option. By default this is <clientID>:<celltype>. 

The interface of a service is defined by its TD. It is highly recommended to match this interface with a @type name when client code is used that implements this interface. In this case a directory search for an @type can be used to identify matching things.

## Status

This cell is in alpha. It is functional but breaking changes can still happen.


## Usage

The exposed thing can be used 'as-is' by registering an app request hook that handles the requests sent to the device, or it can be embedded into a service.

When using the request hook:  
```go
m := thing.NewExposedThing(applicationID)
m.SetAppRequestHook(func(req,replyTo)error{
    //application request handler code
})
```

See [ExposedThing.go](ExposedThing.go) for details.


